// Package analytics — агрегаты по заказам для админки (US 2.2).
// Все выборки считают только «реализованные» заказы —
// статусы paid|packed|shipped|delivered; pending/cancelled не учитываются.
package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var revenueStatuses = []string{"paid", "packed", "shipped", "delivered"}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Summary — карточки KPI дашборда.
type Summary struct {
	RevenueTotal     float64 `json:"revenue_total"`
	RevenueMonth     float64 `json:"revenue_month"`
	OrdersMonth      int     `json:"orders_month"`
	AvgOrderMonth    float64 `json:"avg_order_month"`
}

// RevenuePoint — точка на графике выручки за день.
type RevenuePoint struct {
	Date    string  `json:"date"`
	Revenue float64 `json:"revenue"`
	Orders  int     `json:"orders"`
}

// TopProduct — строка топа продаж.
type TopProduct struct {
	ProductID uuid.UUID `json:"product_id"`
	Name      string    `json:"name"`
	Brand     string    `json:"brand"`
	Qty       int       `json:"qty"`
	Revenue   float64   `json:"revenue"`
}

// Summary отдаёт KPI-агрегаты.
// RevenueTotal — за всё время, остальные — за последние 30 дней.
func (r *Repository) Summary(ctx context.Context) (Summary, error) {
	var s Summary
	err := r.pool.QueryRow(ctx, `
		WITH realized AS (
			SELECT total, created_at
			FROM orders
			WHERE status = ANY($1)
		)
		SELECT
			COALESCE(SUM(total), 0) AS revenue_total,
			COALESCE(SUM(total) FILTER (WHERE created_at >= NOW() - INTERVAL '30 days'), 0) AS revenue_month,
			COUNT(*) FILTER (WHERE created_at >= NOW() - INTERVAL '30 days') AS orders_month
		FROM realized`, revenueStatuses).Scan(&s.RevenueTotal, &s.RevenueMonth, &s.OrdersMonth)
	if err != nil {
		return s, err
	}
	if s.OrdersMonth > 0 {
		s.AvgOrderMonth = s.RevenueMonth / float64(s.OrdersMonth)
	}
	return s, nil
}

// Revenue возвращает точки графика по дням в [from..to] включительно.
// Пустые дни не заполняются на стороне БД — их добавит клиент если нужно.
func (r *Repository) Revenue(ctx context.Context, from, to time.Time) ([]RevenuePoint, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DATE(created_at)::text AS day,
		       COALESCE(SUM(total), 0)::float8 AS revenue,
		       COUNT(*)::int AS orders
		FROM orders
		WHERE status = ANY($1)
		  AND created_at >= $2
		  AND created_at < $3
		GROUP BY day
		ORDER BY day`, revenueStatuses, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RevenuePoint
	for rows.Next() {
		var p RevenuePoint
		if err := rows.Scan(&p.Date, &p.Revenue, &p.Orders); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// TopProducts — топ по сумме выручки среди «реализованных» заказов.
func (r *Repository) TopProducts(ctx context.Context, limit int) ([]TopProduct, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	rows, err := r.pool.Query(ctx, `
		SELECT
			oi.product_id,
			COALESCE(p.name, oi.name) AS name,
			COALESCE(p.brand, oi.brand) AS brand,
			SUM(oi.qty)::int AS qty,
			SUM(oi.price * oi.qty)::float8 AS revenue
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		LEFT JOIN products p ON p.id = oi.product_id
		WHERE o.status = ANY($1)
		GROUP BY oi.product_id, p.name, p.brand, oi.name, oi.brand
		ORDER BY revenue DESC
		LIMIT $2`, revenueStatuses, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TopProduct
	for rows.Next() {
		var t TopProduct
		if err := rows.Scan(&t.ProductID, &t.Name, &t.Brand, &t.Qty, &t.Revenue); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
