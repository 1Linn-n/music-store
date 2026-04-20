package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUserNotFound возвращается когда пользователь не найден.
var ErrUserNotFound = errors.New("user not found")

// ErrEmailTaken возвращается при попытке регистрации с уже занятой почтой.
var ErrEmailTaken = errors.New("email already taken")

// ErrRefreshNotFound — refresh-токен отсутствует или отозван/просрочен.
var ErrRefreshNotFound = errors.New("refresh token not found or expired")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const userCols = `id, email, password_hash, full_name, phone, role, is_active, oauth_provider, oauth_sub, created_at, updated_at`

func scanUser(row pgx.Row, u *User) error {
	return row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Role, &u.IsActive,
		&u.OAuthProvider, &u.OAuthSub, &u.CreatedAt, &u.UpdatedAt,
	)
}

// CreateUser вставляет пользователя. На уникальном e-mail возвращает ErrEmailTaken.
func (r *Repository) CreateUser(ctx context.Context, u *User) error {
	const q = `
		INSERT INTO users (email, password_hash, full_name, phone, role, oauth_provider, oauth_sub)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, is_active, created_at, updated_at`
	err := r.pool.QueryRow(ctx, q,
		u.Email, u.PasswordHash, u.FullName, u.Phone, u.Role, u.OAuthProvider, u.OAuthSub,
	).Scan(&u.ID, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE email = $1`, email), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) FindUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var u User
	err := scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE id = $1`, id), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// ListUsers отдаёт постраничный список пользователей для админки.
// q — подстрока по email или full_name (ILIKE).
func (r *Repository) ListUsers(ctx context.Context, q string, limit, offset int) ([]User, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	args := make([]any, 0, 3)
	where := ""
	if s := strings.TrimSpace(q); s != "" {
		args = append(args, "%"+s+"%")
		where = fmt.Sprintf(" WHERE email ILIKE $%d OR full_name ILIKE $%d", len(args), len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	listQ := fmt.Sprintf(`SELECT %s FROM users%s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		userCols, where, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := scanUser(rows, &u); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

// SetUserActive переключает флаг is_active пользователя.
// При блокировке — отзываем все активные refresh-токены, чтобы сессии закрылись раньше.
func (r *Repository) SetUserActive(ctx context.Context, id uuid.UUID, active bool) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var u User
	err = scanUser(tx.QueryRow(ctx,
		`UPDATE users SET is_active = $2, updated_at = NOW() WHERE id = $1 RETURNING `+userCols,
		id, active), &u)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if !active {
		if _, err := tx.Exec(ctx,
			`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`,
			id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

// FindOrCreateOAuthUser ищет пользователя по (provider, sub). Если нет — создаёт.
func (r *Repository) FindOrCreateOAuthUser(ctx context.Context, provider, sub, email, fullName string) (*User, error) {
	var u User
	err := scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE oauth_provider = $1 AND oauth_sub = $2`,
		provider, sub), &u)
	if err == nil {
		return &u, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	u = User{
		Email:         email,
		PasswordHash:  "",
		FullName:      fullName,
		Role:          RoleCustomer,
		OAuthProvider: provider,
		OAuthSub:      sub,
	}
	if err := r.CreateUser(ctx, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) SaveRefreshToken(ctx context.Context, t *RefreshToken) error {
	const q = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, user_agent, ip)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, q, t.UserID, t.TokenHash, t.ExpiresAt, t.UserAgent, t.IP).
		Scan(&t.ID, &t.CreatedAt)
}

// TakeRefreshToken находит активный refresh по хешу и отзывает его
// в одной транзакции (rotation): возвращает исходный токен.
func (r *Repository) TakeRefreshToken(ctx context.Context, hash string) (*RefreshToken, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const q = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, user_agent, ip, created_at
		FROM refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
		FOR UPDATE`
	var t RefreshToken
	err = tx.QueryRow(ctx, q, hash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.UserAgent, &t.IP, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRefreshNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, t.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	revoked := time.Now()
	t.RevokedAt = &revoked
	return &t, nil
}

// RevokeAllUserRefreshTokens — для logout.
func (r *Repository) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`,
		userID)
	return err
}

// isUniqueViolation проверяет, что ошибка — нарушение уникального ограничения.
func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
