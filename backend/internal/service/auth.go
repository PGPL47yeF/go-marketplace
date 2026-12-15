package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"marketplace/internal/auth"
	"marketplace/internal/domain"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 72 // ограничение bcrypt
	maxEmailLen    = 254
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

type AuthService struct {
	users      UserRepository
	jwt        *auth.JWTManager
	refreshTTL time.Duration
	now        func() time.Time
}

func NewAuthService(users UserRepository, jwt *auth.JWTManager, refreshTTL time.Duration) *AuthService {
	return &AuthService{users: users, jwt: jwt, refreshTTL: refreshTTL, now: time.Now}
}

// NormalizeEmail приводит email к каноническому виду, в котором он хранится в БД.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateCredentials(email, password string) error {
	verr := domain.NewValidationError()
	switch {
	case email == "":
		verr.Add("email", "обязательное поле")
	case len(email) > maxEmailLen:
		verr.Add("email", "слишком длинный email")
	default:
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
			verr.Add("email", "некорректный email")
		}
	}
	switch n := utf8.RuneCountInString(password); {
	case n < minPasswordLen:
		verr.Add("password", fmt.Sprintf("минимум %d символов", minPasswordLen))
	case len(password) > maxPasswordLen:
		verr.Add("password", fmt.Sprintf("максимум %d байт", maxPasswordLen))
	}
	return verr.OrNil()
}

func (s *AuthService) Register(ctx context.Context, email, password string) (domain.User, TokenPair, error) {
	email = NormalizeEmail(email)
	if err := validateCredentials(email, password); err != nil {
		return domain.User{}, TokenPair{}, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	user, err := s.users.CreateUser(ctx, email, hash)
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			verr := domain.NewValidationError()
			verr.Add("email", "пользователь с таким email уже существует")
			return domain.User{}, TokenPair{}, fmt.Errorf("%w: %w", domain.ErrConflict, verr)
		}
		return domain.User{}, TokenPair{}, fmt.Errorf("create user: %w", err)
	}
	tokens, err := s.issueTokens(ctx, user.ID)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	return user, tokens, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (domain.User, TokenPair, error) {
	email = NormalizeEmail(email)
	if email == "" || password == "" || len(password) > maxPasswordLen {
		return domain.User{}, TokenPair{}, domain.ErrInvalidCredentials
	}
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			auth.CompareWithDummy(password)
			return domain.User{}, TokenPair{}, domain.ErrInvalidCredentials
		}
		return domain.User{}, TokenPair{}, fmt.Errorf("get user: %w", err)
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return domain.User{}, TokenPair{}, domain.ErrInvalidCredentials
	}
	tokens, err := s.issueTokens(ctx, user.ID)
	if err != nil {
		return domain.User{}, TokenPair{}, err
	}
	return user, tokens, nil
}

// Refresh обменивает refresh-токен на новую пару (старый токен становится недействительным).
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	if refreshToken == "" {
		return TokenPair{}, domain.ErrUnauthorized
	}
	userID, expiresAt, err := s.users.ConsumeRefreshToken(ctx, auth.HashRefreshToken(refreshToken))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return TokenPair{}, domain.ErrUnauthorized
		}
		return TokenPair{}, fmt.Errorf("consume refresh token: %w", err)
	}
	if !expiresAt.After(s.now()) {
		return TokenPair{}, domain.ErrUnauthorized
	}
	return s.issueTokens(ctx, userID)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	if err := s.users.DeleteRefreshToken(ctx, auth.HashRefreshToken(refreshToken)); err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}
	return nil
}

func (s *AuthService) Me(ctx context.Context, userID int64) (domain.User, error) {
	return s.users.GetUserByID(ctx, userID)
}

// Authenticate проверяет access-токен и возвращает id пользователя.
func (s *AuthService) Authenticate(token string) (int64, error) {
	id, err := s.jwt.Parse(token)
	if err != nil {
		return 0, domain.ErrUnauthorized
	}
	return id, nil
}

func (s *AuthService) issueTokens(ctx context.Context, userID int64) (TokenPair, error) {
	access, err := s.jwt.Issue(userID)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := auth.NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	expiresAt := s.now().Add(s.refreshTTL)
	if err := s.users.SaveRefreshToken(ctx, userID, auth.HashRefreshToken(refresh), expiresAt); err != nil {
		return TokenPair{}, fmt.Errorf("save refresh token: %w", err)
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: s.jwt.TTL()}, nil
}
