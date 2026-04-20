package review

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/notifier"
)

// Service — бизнес-логика: проверка eligibility, нотификация админов.
type Service struct {
	repo *Repository
	fcm  *notifier.Client
}

func NewService(repo *Repository, fcm *notifier.Client) *Service {
	return &Service{repo: repo, fcm: fcm}
}

func (s *Service) Create(ctx context.Context, userID, productID uuid.UUID, rating int, text string) (*Review, error) {
	ok, err := s.repo.IsEligible(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotEligible
	}
	rv, err := s.repo.Create(ctx, CreateInput{
		ProductID: productID, UserID: userID, Rating: rating, Text: text,
	})
	if err != nil {
		return nil, err
	}
	s.notifyAdminsAboutNewReview(ctx, rv)
	return rv, nil
}

func (s *Service) notifyAdminsAboutNewReview(ctx context.Context, rv *Review) {
	if s.fcm == nil {
		return
	}
	name, _ := s.repo.ProductName(ctx, rv.ProductID)
	if name == "" {
		name = "товар"
	}
	title := "Новый отзыв"
	body := fmt.Sprintf("%s — %d★", name, rv.Rating)
	s.fcm.SendAsync(ctx, notifier.ToRole("admin", title, body, map[string]string{
		"type":       "new_review",
		"review_id":  rv.ID.String(),
		"product_id": rv.ProductID.String(),
	}))
}

// SetHidden — модерация; аналог репозитория, но под сервисный API.
func (s *Service) SetHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	return s.repo.SetHidden(ctx, id, hidden)
}
