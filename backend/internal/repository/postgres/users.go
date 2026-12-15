package postgres

import (
	"context"
	"io/fs"
	"time"

	"marketplace/internal/domain"
	"marketplace/internal/repository/postgres/sqlcdb"
)

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func toUser(u sqlcdb.User) domain.User {
	return domain.User{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash, CreatedAt: u.CreatedAt}
}

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	u, err := s.q.CreateUser(ctx, sqlcdb.CreateUserParams{Email: email, PasswordHash: passwordHash})
	if err != nil {
		return domain.User{}, mapErr(err)
	}
	return toUser(u), nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, mapErr(err)
	}
	return toUser(u), nil
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, mapErr(err)
	}
	return toUser(u), nil
}

func (s *Store) SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	return mapErr(s.q.CreateRefreshToken(ctx, sqlcdb.CreateRefreshTokenParams{
		UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt,
	}))
}

func (s *Store) ConsumeRefreshToken(ctx context.Context, tokenHash string) (int64, time.Time, error) {
	row, err := s.q.ConsumeRefreshToken(ctx, tokenHash)
	if err != nil {
		return 0, time.Time{}, mapErr(err)
	}
	return row.UserID, row.ExpiresAt, nil
}

func (s *Store) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	return mapErr(s.q.DeleteRefreshToken(ctx, tokenHash))
}
