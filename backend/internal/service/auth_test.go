package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"marketplace/internal/auth"
	"marketplace/internal/domain"
	"marketplace/internal/service"
	"marketplace/internal/service/mocks"
)

func newAuthService(t *testing.T) (*service.AuthService, *mocks.UserRepository) {
	t.Helper()
	repo := mocks.NewUserRepository(t)
	jwt := auth.NewJWTManager(strings.Repeat("s", 32), time.Minute)
	return service.NewAuthService(repo, jwt, time.Hour), repo
}

func TestRegister_Success(t *testing.T) {
	svc, repo := newAuthService(t)
	ctx := context.Background()

	repo.EXPECT().CreateUser(mock.Anything, "user@example.com", mock.AnythingOfType("string")).
		RunAndReturn(func(_ context.Context, email, hash string) (domain.User, error) {
			assert.NotEqual(t, "password123", hash, "пароль не должен храниться в открытом виде")
			assert.True(t, auth.CheckPassword(hash, "password123"))
			return domain.User{ID: 7, Email: email}, nil
		})
	repo.EXPECT().SaveRefreshToken(mock.Anything, int64(7), mock.AnythingOfType("string"), mock.AnythingOfType("time.Time")).
		Return(nil)

	user, tokens, err := svc.Register(ctx, "  User@Example.COM ", "password123")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", user.Email)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)

	id, err := svc.Authenticate(tokens.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, int64(7), id)
}

func TestRegister_Validation(t *testing.T) {
	cases := []struct {
		name     string
		email    string
		password string
		field    string
	}{
		{"empty email", "", "password123", "email"},
		{"invalid email", "not-an-email", "password123", "email"},
		{"email without domain zone", "user@localhost", "password123", "email"},
		{"email with name", "Bob <bob@example.com>", "password123", "email"},
		{"short password", "user@example.com", "short", "password"},
		{"too long password", "user@example.com", strings.Repeat("a", 73), "password"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newAuthService(t) // репозиторий не должен вызываться
			_, _, err := svc.Register(context.Background(), tc.email, tc.password)

			var verr *domain.ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Contains(t, verr.Fields, tc.field)
		})
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, repo := newAuthService(t)
	repo.EXPECT().CreateUser(mock.Anything, "dup@example.com", mock.Anything).Return(domain.User{}, domain.ErrConflict)

	_, _, err := svc.Register(context.Background(), "dup@example.com", "password123")
	require.ErrorIs(t, err, domain.ErrConflict)
	var verr *domain.ValidationError
	require.ErrorAs(t, err, &verr)
	assert.Contains(t, verr.Fields, "email")
}

func TestLogin_Success(t *testing.T) {
	svc, repo := newAuthService(t)
	hash, err := auth.HashPassword("password123")
	require.NoError(t, err)

	repo.EXPECT().GetUserByEmail(mock.Anything, "user@example.com").
		Return(domain.User{ID: 3, Email: "user@example.com", PasswordHash: hash}, nil)
	repo.EXPECT().SaveRefreshToken(mock.Anything, int64(3), mock.Anything, mock.Anything).Return(nil)

	user, tokens, err := svc.Login(context.Background(), "USER@example.com", "password123")
	require.NoError(t, err)
	assert.Equal(t, int64(3), user.ID)
	assert.NotEmpty(t, tokens.AccessToken)
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, repo := newAuthService(t)
	hash, err := auth.HashPassword("password123")
	require.NoError(t, err)
	repo.EXPECT().GetUserByEmail(mock.Anything, "user@example.com").
		Return(domain.User{ID: 3, Email: "user@example.com", PasswordHash: hash}, nil)

	_, _, err = svc.Login(context.Background(), "user@example.com", "wrong-password")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc, repo := newAuthService(t)
	repo.EXPECT().GetUserByEmail(mock.Anything, "ghost@example.com").Return(domain.User{}, domain.ErrNotFound)

	_, _, err := svc.Login(context.Background(), "ghost@example.com", "password123")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials, "ответ не должен раскрывать, существует ли email")
}

func TestLogin_EmptyCredentials(t *testing.T) {
	svc, _ := newAuthService(t)
	_, _, err := svc.Login(context.Background(), "", "")
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_RepositoryError(t *testing.T) {
	svc, repo := newAuthService(t)
	boom := errors.New("db is down")
	repo.EXPECT().GetUserByEmail(mock.Anything, "user@example.com").Return(domain.User{}, boom)

	_, _, err := svc.Login(context.Background(), "user@example.com", "password123")
	assert.ErrorIs(t, err, boom)
	assert.NotErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestRefresh_RotatesToken(t *testing.T) {
	svc, repo := newAuthService(t)
	repo.EXPECT().ConsumeRefreshToken(mock.Anything, auth.HashRefreshToken("old-token")).
		Return(int64(5), time.Now().Add(time.Hour), nil)
	repo.EXPECT().SaveRefreshToken(mock.Anything, int64(5), mock.Anything, mock.Anything).Return(nil)

	tokens, err := svc.Refresh(context.Background(), "old-token")
	require.NoError(t, err)
	assert.NotEqual(t, "old-token", tokens.RefreshToken)
}

func TestRefresh_Expired(t *testing.T) {
	svc, repo := newAuthService(t)
	repo.EXPECT().ConsumeRefreshToken(mock.Anything, mock.Anything).
		Return(int64(5), time.Now().Add(-time.Minute), nil)

	_, err := svc.Refresh(context.Background(), "old-token")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestRefresh_UnknownToken(t *testing.T) {
	svc, repo := newAuthService(t)
	repo.EXPECT().ConsumeRefreshToken(mock.Anything, mock.Anything).Return(0, time.Time{}, domain.ErrNotFound)

	_, err := svc.Refresh(context.Background(), "unknown")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestAuthenticate_InvalidToken(t *testing.T) {
	svc, _ := newAuthService(t)
	_, err := svc.Authenticate("garbage")
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}
