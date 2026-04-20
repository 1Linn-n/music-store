// Package payment — интеграция с платёжным шлюзом (YooKassa) и хранение платежей.
// US 1.9: оплата заказа.
package payment

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusSucceeded = "succeeded"
	StatusCancelled = "cancelled"
	StatusFailed    = "failed"
)

const (
	ProviderYooKassa = "yookassa"
	ProviderStub     = "stub"
)

// Payment — запись платежа в БД.
type Payment struct {
	ID         uuid.UUID       `json:"id"`
	OrderID    uuid.UUID       `json:"order_id"`
	Provider   string          `json:"provider"`
	ExternalID string          `json:"external_id"`
	Status     string          `json:"status"`
	Amount     float64         `json:"amount"`
	Currency   string          `json:"currency"`
	ConfirmURL string          `json:"confirm_url"`
	Raw        json.RawMessage `json:"-"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	PaidAt     *time.Time      `json:"paid_at,omitempty"`
}

// CreateInput — параметры для старта платежа.
type CreateInput struct {
	OrderID   uuid.UUID
	Amount    float64
	Currency  string
	ReturnURL string
}
