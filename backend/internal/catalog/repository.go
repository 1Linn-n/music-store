package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrSKUTaken         = errors.New("sku already taken")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// --- Categories ---

func (r *Repository) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, name, slug, created_at
		FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repository) GetCategory(ctx context.Context, id uuid.UUID) (*Category, error) {
	var c Category
	err := r.pool.QueryRow(ctx, `
		SELECT id, parent_id, name, slug, created_at
		FROM categories WHERE id = $1`, id).
		Scan(&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *Repository) CreateCategory(ctx context.Context, c *Category) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO categories (parent_id, name, slug)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`, c.ParentID, c.Name, c.Slug).
		Scan(&c.ID, &c.CreatedAt)
}

// --- Products ---

const productCols = `id, category_id, sku, name, brand, description, price, stock, image_urls, attrs, active, created_at, updated_at`

func scanProduct(row pgx.Row, p *Product) error {
	return row.Scan(
		&p.ID, &p.CategoryID, &p.SKU, &p.Name, &p.Brand, &p.Description,
		&p.Price, &p.Stock, &p.ImageURLs, &p.Attrs, &p.Active, &p.CreatedAt, &p.UpdatedAt,
	)
}

func (r *Repository) GetProduct(ctx context.Context, id uuid.UUID) (*Product, error) {
	var p Product
	err := scanProduct(r.pool.QueryRow(ctx, `SELECT `+productCols+` FROM products WHERE id = $1`, id), &p)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetProductsByIDs(ctx context.Context, ids []uuid.UUID) ([]Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+productCols+` FROM products WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := scanProduct(rows, &p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ListProducts строит фильтрующий запрос. Поиск по имени/бренду делается
// через pg_trgm; если подключён Elasticsearch — Service предпочитает его.
func (r *Repository) ListProducts(ctx context.Context, f ListFilter) ([]Product, int, error) {
	args := make([]any, 0, 8)
	where := make([]string, 0, 8)

	if f.OnlyActive {
		where = append(where, "active = TRUE")
	}
	if f.CategoryID != nil {
		args = append(args, *f.CategoryID)
		where = append(where, fmt.Sprintf("category_id = $%d", len(args)))
	}
	if f.Brand != "" {
		args = append(args, f.Brand)
		where = append(where, fmt.Sprintf("brand ILIKE $%d", len(args)))
	}
	if f.MinPrice != nil {
		args = append(args, *f.MinPrice)
		where = append(where, fmt.Sprintf("price >= $%d", len(args)))
	}
	if f.MaxPrice != nil {
		args = append(args, *f.MaxPrice)
		where = append(where, fmt.Sprintf("price <= $%d", len(args)))
	}
	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR brand ILIKE $%d)", len(args), len(args)))
	}

	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}

	sort := "created_at DESC"
	switch f.SortBy {
	case "name":
		sort = "name"
	case "price":
		sort = "price"
	case "created_at":
		sort = "created_at"
	}
	if f.SortDesc && !strings.Contains(sort, "DESC") {
		sort += " DESC"
	}

	limit := f.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products`+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	q := `SELECT ` + productCols + ` FROM products` + clause +
		fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", sort, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := scanProduct(rows, &p); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func (r *Repository) CreateProduct(ctx context.Context, p *Product) error {
	const q = `
		INSERT INTO products (category_id, sku, name, brand, description, price, stock, image_urls, attrs, active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, q,
		p.CategoryID, p.SKU, p.Name, p.Brand, p.Description, p.Price, p.Stock,
		p.ImageURLs, p.Attrs, p.Active,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrSKUTaken
		}
		return err
	}
	return nil
}

func (r *Repository) UpdateProduct(ctx context.Context, p *Product) error {
	const q = `
		UPDATE products SET
			category_id = $2, sku = $3, name = $4, brand = $5, description = $6,
			price = $7, stock = $8, image_urls = $9, attrs = $10, active = $11, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`
	err := r.pool.QueryRow(ctx, q,
		p.ID, p.CategoryID, p.SKU, p.Name, p.Brand, p.Description, p.Price, p.Stock,
		p.ImageURLs, p.Attrs, p.Active,
	).Scan(&p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProductNotFound
		}
		if isUniqueViolation(err) {
			return ErrSKUTaken
		}
		return err
	}
	return nil
}

func (r *Repository) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// AppendImage добавляет URL в конец image_urls и возвращает актуальный массив.
func (r *Repository) AppendImage(ctx context.Context, id uuid.UUID, url string) ([]string, error) {
	var out []string
	err := r.pool.QueryRow(ctx, `
		UPDATE products
		SET image_urls = array_append(image_urls, $2), updated_at = NOW()
		WHERE id = $1
		RETURNING image_urls`, id, url).Scan(&out)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return out, nil
}

// ReplaceImages заменяет массив image_urls целиком и возвращает его.
func (r *Repository) ReplaceImages(ctx context.Context, id uuid.UUID, urls []string) ([]string, error) {
	if urls == nil {
		urls = []string{}
	}
	var out []string
	err := r.pool.QueryRow(ctx, `
		UPDATE products
		SET image_urls = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING image_urls`, id, urls).Scan(&out)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return out, nil
}

// RemoveImage вычищает URL из массива image_urls, возвращает актуальный массив.
func (r *Repository) RemoveImage(ctx context.Context, id uuid.UUID, url string) ([]string, error) {
	var out []string
	err := r.pool.QueryRow(ctx, `
		UPDATE products
		SET image_urls = array_remove(image_urls, $2), updated_at = NOW()
		WHERE id = $1
		RETURNING image_urls`, id, url).Scan(&out)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return out, nil
}

// DecrementStock атомарно уменьшает остаток. Возвращает ошибку, если не хватает.
// Используется order-service при оформлении заказа.
func (r *Repository) DecrementStock(ctx context.Context, id uuid.UUID, qty int) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE products SET stock = stock - $2 WHERE id = $1 AND stock >= $2`, id, qty)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("insufficient stock for product %s", id)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
