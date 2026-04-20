package payment

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrPaymentNotFound = errors.New("payment not found")

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const cols = `id, order_id, provider, external_id, status, amount, currency, confirm_url, raw, created_at, updated_at, paid_at`

func scan(row pgx.Row, p *Payment) error {
	return row.Scan(&p.ID, &p.OrderID, &p.Provider, &p.ExternalID, &p.Status,
		&p.Amount, &p.Currency, &p.ConfirmURL, &p.Raw, &p.CreatedAt, &p.UpdatedAt, &p.PaidAt)
}

func (r *Repository) Create(ctx context.Context, p *Payment) error {
	return scan(r.pool.QueryRow(ctx, `
		INSERT INTO payments (order_id, provider, external_id, status, amount, currency, confirm_url, raw)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+cols,
		p.OrderID, p.Provider, p.ExternalID, p.Status, p.Amount, p.Currency, p.ConfirmURL, p.Raw,
	), p)
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*Payment, error) {
	var p Payment
	row := r.pool.QueryRow(ctx, `SELECT `+cols+` FROM payments WHERE id = $1`, id)
	if err := scan(row, &p); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetByExternalID(ctx context.Context, provider, externalID string) (*Payment, error) {
	var p Payment
	row := r.pool.QueryRow(ctx,
		`SELECT `+cols+` FROM payments WHERE provider = $1 AND external_id = $2`,
		provider, externalID)
	if err := scan(row, &p); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) ListByOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+cols+` FROM payments WHERE order_id = $1 ORDER BY created_at DESC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Payment
	for rows.Next() {
		var p Payment
		if err := scan(rows, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateStatus обновляет статус платежа и (если succeeded) фиксирует paid_at.
func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*Payment, error) {
	var p Payment
	row := r.pool.QueryRow(ctx, `
		UPDATE payments SET
			status = $2,
			paid_at = CASE WHEN $2 = 'succeeded' THEN NOW() ELSE paid_at END
		WHERE id = $1
		RETURNING `+cols, id, status)
	if err := scan(row, &p); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return &p, nil
}
