// Package review — отзывы на товары (US 1.9), модерация (флаг hidden).
package review

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	UserID    uuid.UUID `json:"user_id"`
	Rating    int       `json:"rating"`
	Text      string    `json:"text"`
	PhotoURLs []string  `json:"photo_urls"`
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WithAuthor — отзыв с минимальным полем author_name (ФИО пользователя).
type WithAuthor struct {
	Review
	AuthorName string `json:"author_name"`
}

type CreateInput struct {
	ProductID uuid.UUID
	UserID    uuid.UUID
	Rating    int
	Text      string
}

type ListFilter struct {
	ProductID *uuid.UUID
	UserID    *uuid.UUID
	OnlyVisible bool // true для публичного списка, false для админки
	Limit     int
	Offset    int
}
