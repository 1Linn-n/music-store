// Package cart — корзина покупателя (US 1.5).
//
// Одна корзина на пользователя; хранится в PostgreSQL (таблицы carts/cart_items).
// Хранит только product_id + qty; актуальная цена и остаток подгружаются из catalog
// при чтении (cart-service обращается к catalog-service по HTTP).
package cart

import (
	"time"

	"github.com/google/uuid"
)

// Cart — корзина (метаданные, без позиций).
type Cart struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Item — позиция корзины в БД.
type Item struct {
	ID        uuid.UUID `json:"id"`
	CartID    uuid.UUID `json:"cart_id"`
	ProductID uuid.UUID `json:"product_id"`
	Qty       int       `json:"qty"`
	AddedAt   time.Time `json:"added_at"`
}

// ItemView — позиция, обогащённая данными товара, — отдаётся клиенту.
type ItemView struct {
	ProductID uuid.UUID `json:"product_id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Brand     string    `json:"brand"`
	Price     float64   `json:"price"`
	Stock     int       `json:"stock"`
	ImageURL  string    `json:"image_url"`
	Qty       int       `json:"qty"`
	Subtotal  float64   `json:"subtotal"`
	Active    bool      `json:"active"`
}

// View — корзина с позициями и итогом.
type View struct {
	Items    []ItemView `json:"items"`
	Total    float64    `json:"total"`
	Quantity int        `json:"quantity"`
}
