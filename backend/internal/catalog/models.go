// Package catalog — категории, товары, полнотекстовый поиск (ES + PG trgm).
package catalog

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Category — узел иерархического каталога.
type Category struct {
	ID        uuid.UUID  `json:"id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	CreatedAt time.Time  `json:"created_at"`
}

// Product — карточка товара.
type Product struct {
	ID          uuid.UUID       `json:"id"`
	CategoryID  uuid.UUID       `json:"category_id"`
	SKU         string          `json:"sku"`
	Name        string          `json:"name"`
	Brand       string          `json:"brand"`
	Description string          `json:"description"`
	Price       float64         `json:"price"`
	Stock       int             `json:"stock"`
	ImageURLs   []string        `json:"image_urls"`
	Attrs       json.RawMessage `json:"attrs"`
	Active      bool            `json:"active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// ListFilter — параметры GET /products.
type ListFilter struct {
	Query      string
	CategoryID *uuid.UUID
	Brand      string
	MinPrice   *float64
	MaxPrice   *float64
	Limit      int
	Offset     int
	SortBy     string // name | price | created_at
	SortDesc   bool
	OnlyActive bool
}
