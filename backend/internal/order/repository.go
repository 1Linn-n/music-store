package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrEmptyCart          = errors.New("cart is empty")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrInvalidTransition  = errors.New("invalid status transition")
	ErrProductInactive    = errors.New("product is inactive")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const orderCols = `id, user_id, status, total, currency, delivery_method, delivery_address,
customer_name, customer_phone, notes, created_at, updated_at`

func scanOrder(row pgx.Row, o *Order) error {
	return row.Scan(
		&o.ID, &o.UserID, &o.Status, &o.Total, &o.Currency,
		&o.DeliveryMethod, &o.DeliveryAddress, &o.CustomerName, &o.CustomerPhone,
		&o.Notes, &o.CreatedAt, &o.UpdatedAt,
	)
}

// CreateFromCart оформляет заказ в одной транзакции: снимает остатки,
// переносит позиции из корзины, очищает корзину. Возвращает созданный заказ.
func (r *Repository) CreateFromCart(ctx context.Context, userID uuid.UUID, in CreateInput) (*OrderWithItems, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Лочим корзину пользователя
	var cartID uuid.UUID
	if err := tx.QueryRow(ctx,
		`SELECT id FROM carts WHERE user_id = $1 FOR UPDATE`, userID).Scan(&cartID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEmptyCart
		}
		return nil, err
	}

	// Читаем позиции + товары под блокировкой товаров (чтобы атомарно снять остаток)
	rows, err := tx.Query(ctx, `
		SELECT p.id, p.sku, p.name, p.brand, p.price, p.stock, p.active, ci.qty
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.added_at
		FOR UPDATE OF p
	`, cartID)
	if err != nil {
		return nil, err
	}
	type cartLine struct {
		ProductID uuid.UUID
		SKU       string
		Name      string
		Brand     string
		Price     float64
		Stock     int
		Active    bool
		Qty       int
	}
	var lines []cartLine
	for rows.Next() {
		var l cartLine
		if err := rows.Scan(&l.ProductID, &l.SKU, &l.Name, &l.Brand, &l.Price,
			&l.Stock, &l.Active, &l.Qty); err != nil {
			rows.Close()
			return nil, err
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, ErrEmptyCart
	}

	// Валидация остатков/активности + подсчёт суммы
	total := 0.0
	for _, l := range lines {
		if !l.Active {
			return nil, fmt.Errorf("%w: %s", ErrProductInactive, l.Name)
		}
		if l.Stock < l.Qty {
			return nil, fmt.Errorf("%w: %s (have %d, need %d)", ErrInsufficientStock, l.Name, l.Stock, l.Qty)
		}
		total += l.Price * float64(l.Qty)
	}

	// Создаём заказ
	addr := in.DeliveryAddress
	if len(addr) == 0 {
		addr = json.RawMessage(`{}`)
	}
	method := in.DeliveryMethod
	if method == "" {
		method = DeliveryCourier
	}
	o := &Order{}
	if err := scanOrder(tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, status, total, currency, delivery_method,
			delivery_address, customer_name, customer_phone, notes)
		VALUES ($1, 'pending', $2, 'RUB', $3, $4, $5, $6, $7)
		RETURNING `+orderCols,
		userID, total, method, addr, in.CustomerName, in.CustomerPhone, in.Notes,
	), o); err != nil {
		return nil, err
	}

	// Снимаем остатки и вставляем позиции
	items := make([]Item, 0, len(lines))
	for _, l := range lines {
		tag, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock - $2 WHERE id = $1 AND stock >= $2`,
			l.ProductID, l.Qty)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, fmt.Errorf("%w: %s", ErrInsufficientStock, l.Name)
		}
		var it Item
		if err := tx.QueryRow(ctx, `
			INSERT INTO order_items (order_id, product_id, sku, name, brand, price, qty)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, order_id, product_id, sku, name, brand, price, qty, created_at`,
			o.ID, l.ProductID, l.SKU, l.Name, l.Brand, l.Price, l.Qty,
		).Scan(&it.ID, &it.OrderID, &it.ProductID, &it.SKU, &it.Name, &it.Brand,
			&it.Price, &it.Qty, &it.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}

	// Лог статуса
	if _, err := tx.Exec(ctx,
		`INSERT INTO order_status_log (order_id, from_status, to_status, actor_id, note)
		 VALUES ($1, '', 'pending', $2, 'created')`, o.ID, userID); err != nil {
		return nil, err
	}

	// Очищаем корзину
	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &OrderWithItems{Order: *o, Items: items}, nil
}

// GetByID возвращает заказ с позициями. Если userID != nil — проверяет владение.
func (r *Repository) GetByID(ctx context.Context, id uuid.UUID, userID *uuid.UUID) (*OrderWithItems, error) {
	var o Order
	row := r.pool.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id = $1`, id)
	if err := scanOrder(row, &o); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if userID != nil && o.UserID != *userID {
		return nil, ErrOrderNotFound
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, order_id, product_id, sku, name, brand, price, qty, created_at
		FROM order_items WHERE order_id = $1 ORDER BY created_at`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.SKU, &it.Name,
			&it.Brand, &it.Price, &it.Qty, &it.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return &OrderWithItems{Order: o, Items: items}, rows.Err()
}

// List возвращает список заказов с фильтрами и общее количество.
func (r *Repository) List(ctx context.Context, f ListFilter) ([]Order, int, error) {
	args := make([]any, 0, 4)
	where := make([]string, 0, 4)
	if f.UserID != nil {
		args = append(args, *f.UserID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders`+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, limit, f.Offset)
	q := `SELECT ` + orderCols + ` FROM orders` + clause +
		fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Order
	for rows.Next() {
		var o Order
		if err := scanOrder(rows, &o); err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	return out, total, rows.Err()
}

// UpdateStatus меняет статус с проверкой допустимости перехода; логирует изменение.
// cancel=true разрешает переход *->cancelled (для отмены заказа пользователем).
func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, toStatus string, actorID *uuid.UUID, note string) (*Order, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var o Order
	row := tx.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id = $1 FOR UPDATE`, id)
	if err := scanOrder(row, &o); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if !CanTransition(o.Status, toStatus) {
		return nil, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, o.Status, toStatus)
	}

	fromStatus := o.Status
	if err := scanOrder(tx.QueryRow(ctx,
		`UPDATE orders SET status = $2 WHERE id = $1 RETURNING `+orderCols,
		id, toStatus), &o); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO order_status_log (order_id, from_status, to_status, actor_id, note)
		 VALUES ($1, $2, $3, $4, $5)`, id, fromStatus, toStatus, actorID, note); err != nil {
		return nil, err
	}

	// При отмене после snapshot остатков (paid/packed) — вернуть товары.
	// Для pending заказа остатки были сняты при создании — тоже возвращаем.
	if toStatus == StatusCancelled {
		if _, err := tx.Exec(ctx, `
			UPDATE products SET stock = stock + oi.qty
			FROM order_items oi WHERE oi.order_id = $1 AND oi.product_id = products.id`, id); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &o, nil
}

// MarkPaid — перевод заказа в статус paid (вызывается из payment-service после webhook).
func (r *Repository) MarkPaid(ctx context.Context, id uuid.UUID) (*Order, error) {
	return r.UpdateStatus(ctx, id, StatusPaid, nil, "payment confirmed")
}

// StatusLog возвращает журнал изменений статуса заказа.
func (r *Repository) StatusLog(ctx context.Context, id uuid.UUID) ([]StatusLog, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, order_id, from_status, to_status, actor_id, note, created_at
		FROM order_status_log WHERE order_id = $1 ORDER BY created_at`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StatusLog
	for rows.Next() {
		var l StatusLog
		if err := rows.Scan(&l.ID, &l.OrderID, &l.FromStatus, &l.ToStatus,
			&l.ActorID, &l.Note, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
