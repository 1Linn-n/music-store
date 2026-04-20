package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrInvalidCredentials возвращается когда логин или пароль неверны.
var ErrInvalidCredentials = errors.New("invalid credentials")

// ErrAccountDisabled возвращается при попытке входа заблокированного пользователя.
var ErrAccountDisabled = errors.New("account disabled")

// ErrValidation — проблема с данными запроса.
type ErrValidation struct{ Msg string }

func (e ErrValidation) Error() string { return e.Msg }

// Service — бизнес-логика аутентификации.
type Service struct {
	repo *Repository
	jwt  *JWTManager
}

func NewService(repo *Repository, jwt *JWTManager) *Service {
	return &Service{repo: repo, jwt: jwt}
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
	Phone    string
}

// Register создаёт нового пользователя-покупателя и сразу выпускает токены.
func (s *Service) Register(ctx context.Context, in RegisterInput, userAgent, ip string) (*User, *TokenPair, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !validEmail(email) {
		return nil, nil, ErrValidation{Msg: "invalid email"}
	}
	if len(in.Password) < 8 {
		return nil, nil, ErrValidation{Msg: "password must be at least 8 characters"}
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}
	u := &User{
		Email:        email,
		PasswordHash: hash,
		FullName:     strings.TrimSpace(in.FullName),
		Phone:        strings.TrimSpace(in.Phone),
		Role:         RoleCustomer,
	}
	if err := s.repo.CreateUser(ctx, u); err != nil {
		return nil, nil, err
	}
	tp, err := s.issueTokens(ctx, u, userAgent, ip)
	if err != nil {
		return nil, nil, err
	}
	return u, tp, nil
}

// Login проверяет пароль и возвращает токены.
func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (*User, *TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}
	if u.PasswordHash == "" {
		return nil, nil, ErrInvalidCredentials
	}
	if err := CheckPassword(u.PasswordHash, password); err != nil {
		return nil, nil, ErrInvalidCredentials
	}
	if !u.IsActive {
		return nil, nil, ErrAccountDisabled
	}
	tp, err := s.issueTokens(ctx, u, userAgent, ip)
	if err != nil {
		return nil, nil, err
	}
	return u, tp, nil
}

// Refresh принимает плейн refresh-токен, делает rotation и выпускает новую пару.
func (s *Service) Refresh(ctx context.Context, plainRefresh, userAgent, ip string) (*TokenPair, error) {
	if plainRefresh == "" {
		return nil, ErrRefreshNotFound
	}
	hash := HashRefreshToken(plainRefresh)
	old, err := s.repo.TakeRefreshToken(ctx, hash)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.FindUserByID(ctx, old.UserID)
	if err != nil {
		return nil, err
	}
	if !u.IsActive {
		return nil, ErrAccountDisabled
	}
	return s.issueTokens(ctx, u, userAgent, ip)
}

// Logout отзывает все refresh-токены пользователя.
func (s *Service) Logout(ctx context.Context, u *User) error {
	return s.repo.RevokeAllUserRefreshTokens(ctx, u.ID)
}

// LoginOAuth — упрощённый вход через внешнего провайдера (Google/VK).
// Используется обработчиками callback'ов.
func (s *Service) LoginOAuth(ctx context.Context, provider, sub, email, fullName, userAgent, ip string) (*User, *TokenPair, error) {
	u, err := s.repo.FindOrCreateOAuthUser(ctx, provider, sub, strings.ToLower(email), fullName)
	if err != nil {
		return nil, nil, err
	}
	tp, err := s.issueTokens(ctx, u, userAgent, ip)
	if err != nil {
		return nil, nil, err
	}
	return u, tp, nil
}

func (s *Service) issueTokens(ctx context.Context, u *User, userAgent, ip string) (*TokenPair, error) {
	access, exp, err := s.jwt.IssueAccess(u)
	if err != nil {
		return nil, fmt.Errorf("issue access: %w", err)
	}
	plain, hash, err := GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh: %w", err)
	}
	rt := &RefreshToken{
		UserID:    u.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(s.jwt.RefreshTTL()),
		UserAgent: userAgent,
		IP:        ip,
	}
	if err := s.repo.SaveRefreshToken(ctx, rt); err != nil {
		return nil, fmt.Errorf("save refresh: %w", err)
	}
	return &TokenPair{
		AccessToken:  access,
		RefreshToken: plain,
		ExpiresIn:    int(time.Until(exp).Seconds()),
	}, nil
}

func validEmail(s string) bool {
	if len(s) < 3 || len(s) > 254 {
		return false
	}
	at := strings.Index(s, "@")
	if at <= 0 || at == len(s)-1 {
		return false
	}
	if !strings.Contains(s[at+1:], ".") {
		return false
	}
	return true
}
