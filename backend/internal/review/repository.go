package review

import (
	"context"
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrReviewNotFound = errors.New("review not found")
	ErrAlreadyExists  = errors.New("user already reviewed this product")
	ErrNotEligible    = errors.New("only delivered customers can leave a review")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// IsEligible проверяет, что у пользователя есть delivered-заказ с этим товаром.
// Триггер спроса — один раз в момент создания отзыва.
func (r *Repository) IsEligible(ctx context.Context, userID, productID uuid.UUID) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM orders o
			JOIN order_items oi ON oi.order_id = o.id
			WHERE o.user_id = $1 AND oi.product_id = $2 AND o.status = 'delivered'
		)
	`, userID, productID).Scan(&ok)
	return ok, err
}

// Create создаёт отзыв; при конфликте возвращает ErrAlreadyExists.
func (r *Repository) Create(ctx context.Context, in CreateInput) (*Review, error) {
	rv := &Review{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO reviews (product_id, user_id, rating, text)
		VALUES ($1, $2, $3, $4)
		RETURNING id, product_id, user_id, rating, text, photo_urls, hidden, created_at, updated_at
	`, in.ProductID, in.UserID, in.Rating, in.Text).
		Scan(&rv.ID, &rv.ProductID, &rv.UserID, &rv.Rating, &rv.Text, &rv.PhotoURLs, &rv.Hidden, &rv.CreatedAt, &rv.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrAlreadyExists
		}
		return nil, err
	}
	return rv, nil
}

// GetByID возвращает отзыв (в т.ч. скрытый) и его владельца.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Review, error) {
	rv := &Review{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, product_id, user_id, rating, text, photo_urls, hidden, created_at, updated_at
		FROM reviews WHERE id = $1
	`, id).Scan(&rv.ID, &rv.ProductID, &rv.UserID, &rv.Rating, &rv.Text, &rv.PhotoURLs, &rv.Hidden, &rv.CreatedAt, &rv.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}
	return rv, nil
}

// AppendPhoto добавляет URL в photo_urls.
func (r *Repository) AppendPhoto(ctx context.Context, id uuid.UUID, url string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE reviews SET photo_urls = array_append(photo_urls, $2), updated_at = NOW()
		WHERE id = $1
	`, id, url)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReviewNotFound
	}
	return nil
}

// SetHidden меняет флаг hidden (модерация админом).
func (r *Repository) SetHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	tag, err := r.pool.Exec(ctx, `UPDATE reviews SET hidden = $2 WHERE id = $1`, id, hidden)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReviewNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrReviewNotFound
	}
	return nil
}

// List возвращает отзывы по фильтру с присоединённым именем автора.
func (r *Repository) List(ctx context.Context, f ListFilter) ([]WithAuthor, int, error) {
	where := []any{}
	clauses := ""
	if f.ProductID != nil {
		where = append(where, *f.ProductID)
		clauses += " AND r.product_id = $" + strconv.Itoa(len(where))
	}
	if f.UserID != nil {
		where = append(where, *f.UserID)
		clauses += " AND r.user_id = $" + strconv.Itoa(len(where))
	}
	if f.OnlyVisible {
		clauses += " AND r.hidden = FALSE"
	}
	// Подсчёт всего
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM reviews r WHERE 1=1`+clauses, where...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	args := append([]any{}, where...)
	args = append(args, limit, offset)
	rows, err := r.pool.Query(ctx, `
		SELECT r.id, r.product_id, r.user_id, r.rating, r.text, r.photo_urls,
		       r.hidden, r.created_at, r.updated_at, u.full_name
		FROM reviews r
		JOIN users u ON u.id = r.user_id
		WHERE 1=1`+clauses+`
		ORDER BY r.created_at DESC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []WithAuthor
	for rows.Next() {
		var x WithAuthor
		if err := rows.Scan(&x.ID, &x.ProductID, &x.UserID, &x.Rating, &x.Text, &x.PhotoURLs,
			&x.Hidden, &x.CreatedAt, &x.UpdatedAt, &x.AuthorName); err != nil {
			return nil, 0, err
		}
		out = append(out, x)
	}
	return out, total, rows.Err()
}

// AdminUserIDs возвращает user_id всех активных админов для рассылки push-уведомлений.
func (r *Repository) AdminUserIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM users WHERE role = 'admin'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ProductName вспомогалка для текста push.
func (r *Repository) ProductName(ctx context.Context, id uuid.UUID) (string, error) {
	var n string
	err := r.pool.QueryRow(ctx, `SELECT name FROM products WHERE id = $1`, id).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return n, err
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}

