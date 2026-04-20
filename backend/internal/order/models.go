// Package order — оформление заказов (US 1.6), история (US 1.7), смена статуса (US 3.1).
package order

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusPacked    = "packed"
	StatusShipped   = "shipped"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
)

const (
	DeliveryCourier = "courier"
	DeliveryPickup  = "pickup"
	DeliveryPost    = "post"
)

// Order — заказ без позиций.
type Order struct {
	ID              uuid.UUID       `json:"id"`
	UserID          uuid.UUID       `json:"user_id"`
	Status          string          `json:"status"`
	Total           float64         `json:"total"`
	Currency        string          `json:"currency"`
	DeliveryMethod  string          `json:"delivery_method"`
	DeliveryAddress json.RawMessage `json:"delivery_address"`
	CustomerName    string          `json:"customer_name"`
	CustomerPhone   string          `json:"customer_phone"`
	Notes           string          `json:"notes"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// Item — позиция заказа (со снимком цены и названия).
type Item struct {
	ID        uuid.UUID `json:"id"`
	OrderID   uuid.UUID `json:"order_id"`
	ProductID uuid.UUID `json:"product_id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Brand     string    `json:"brand"`
	Price     float64   `json:"price"`
	Qty       int       `json:"qty"`
	CreatedAt time.Time `json:"created_at"`
}

// OrderWithItems — заказ с позициями (ответ API).
type OrderWithItems struct {
	Order
	Items []Item `json:"items"`
}

// StatusLog — запись журнала изменений статуса.
type StatusLog struct {
	ID         int64      `json:"id"`
	OrderID    uuid.UUID  `json:"order_id"`
	FromStatus string     `json:"from_status"`
	ToStatus   string     `json:"to_status"`
	ActorID    *uuid.UUID `json:"actor_id,omitempty"`
	Note       string     `json:"note"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ListFilter — параметры фильтрации для админки.
type ListFilter struct {
	UserID *uuid.UUID
	Status string
	Limit  int
	Offset int
}

// CreateInput — данные для оформления заказа из корзины.
type CreateInput struct {
	DeliveryMethod  string
	DeliveryAddress json.RawMessage
	CustomerName    string
	CustomerPhone   string
	Notes           string
}

// ValidTransitions описывает допустимые переходы статусов.
// pending -> paid | cancelled
// paid    -> packed | cancelled
// packed  -> shipped | cancelled
// shipped -> delivered
var ValidTransitions = map[string][]string{
	StatusPending:   {StatusPaid, StatusCancelled},
	StatusPaid:      {StatusPacked, StatusCancelled},
	StatusPacked:    {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusDelivered},
	StatusDelivered: {},
	StatusCancelled: {},
}

func CanTransition(from, to string) bool {
	for _, s := range ValidTransitions[from] {
		if s == to {
			return true
		}
	}
	return false
}
