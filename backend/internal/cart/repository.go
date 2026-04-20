package cart

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCartNotFound    = errors.New("cart not found")
	ErrItemNotFound    = errors.New("cart item not found")
	ErrProductNotFound = errors.New("product not found")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// GetOrCreate возвращает корзину пользователя, создавая новую при отсутствии.
func (r *Repository) GetOrCreate(ctx context.Context, userID uuid.UUID) (*Cart, error) {
	c := &Cart{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO carts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = carts.updated_at
		RETURNING id, user_id, created_at, updated_at
	`, userID).Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListItems возвращает позиции, соединённые с products.
// Результат уже готов к выдаче клиенту.
func (r *Repository) ListItems(ctx context.Context, cartID uuid.UUID) ([]ItemView, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.sku, p.name, p.brand, p.price, p.stock, p.image_urls, p.active, ci.qty
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.added_at
	`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ItemView
	for rows.Next() {
		var iv ItemView
		var imgs []string
		if err := rows.Scan(&iv.ProductID, &iv.SKU, &iv.Name, &iv.Brand, &iv.Price,
			&iv.Stock, &imgs, &iv.Active, &iv.Qty); err != nil {
			return nil, err
		}
		if len(imgs) > 0 {
			iv.ImageURL = imgs[0]
		}
		iv.Subtotal = iv.Price * float64(iv.Qty)
		out = append(out, iv)
	}
	return out, rows.Err()
}

// UpsertItem добавляет позицию или увеличивает кол-во, если товар уже в корзине.
func (r *Repository) UpsertItem(ctx context.Context, cartID, productID uuid.UUID, qty int) error {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO cart_items (cart_id, product_id, qty)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty
	`, cartID, productID, qty)
	if err != nil {
		if isForeignKeyViolation(err) {
			return ErrProductNotFound
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	return nil
}

// SetItemQty устанавливает точное количество для позиции.
// qty <= 0 удаляет позицию.
func (r *Repository) SetItemQty(ctx context.Context, cartID, productID uuid.UUID, qty int) error {
	if qty <= 0 {
		return r.RemoveItem(ctx, cartID, productID)
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE cart_items SET qty = $3 WHERE cart_id = $1 AND product_id = $2`,
		cartID, productID, qty)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (r *Repository) RemoveItem(ctx context.Context, cartID, productID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`,
		cartID, productID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (r *Repository) Clear(ctx context.Context, cartID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID)
	return err
}

func isForeignKeyViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23503"
	}
	return false
}
