package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/order"
)

var ErrOrderNotPayable = errors.New("order is not in payable state")

// Service — бизнес-логика платежей. Интегрирует Payment.Repository,
// YooKassaClient и order.Repository (для обновления статуса заказа).
type Service struct {
	repo       *Repository
	yk         *YooKassaClient
	orders     *order.Repository
}

func NewService(repo *Repository, yk *YooKassaClient, orders *order.Repository) *Service {
	return &Service{repo: repo, yk: yk, orders: orders}
}

// Create инициирует платёж по заказу. Проверяет, что заказ принадлежит пользователю
// и находится в статусе pending.
func (s *Service) Create(ctx context.Context, userID, orderID uuid.UUID, returnURL string) (*Payment, error) {
	ord, err := s.orders.GetByID(ctx, orderID, &userID)
	if err != nil {
		return nil, err
	}
	if ord.Status != order.StatusPending {
		return nil, fmt.Errorf("%w: %s", ErrOrderNotPayable, ord.Status)
	}

	req := YKCreateReq{
		Amount: YKAmount{
			Value:    strconv.FormatFloat(ord.Total, 'f', 2, 64),
			Currency: ord.Currency,
		},
		Confirmation: YKConfirmation{Type: "redirect", ReturnURL: returnURL},
		Capture:      true,
		Description:  "Order " + ord.ID.String(),
		Metadata:     map[string]string{"order_id": ord.ID.String()},
	}
	ykPay, raw, err := s.yk.CreatePayment(ctx, req, ord.ID.String())
	if err != nil {
		return nil, err
	}
	p := &Payment{
		OrderID:    ord.ID,
		Provider:   ProviderYooKassa,
		ExternalID: ykPay.ID,
		Status:     ykStatusToLocal(ykPay.Status),
		Amount:     ord.Total,
		Currency:   ord.Currency,
		ConfirmURL: ykPay.Confirmation.ConfirmationURL,
		Raw:        json.RawMessage(raw),
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// HandleWebhook обрабатывает событие от YooKassa. Обновляет статус платежа
// и при succeeded переводит заказ в статус paid.
func (s *Service) HandleWebhook(ctx context.Context, event WebhookEvent) error {
	if event.Object.ID == "" {
		return errors.New("missing payment id")
	}
	p, err := s.repo.GetByExternalID(ctx, ProviderYooKassa, event.Object.ID)
	if err != nil {
		return err
	}
	status := ykStatusToLocal(event.Object.Status)
	p, err = s.repo.UpdateStatus(ctx, p.ID, status)
	if err != nil {
		return err
	}
	if status == StatusSucceeded {
		if _, err := s.orders.MarkPaid(ctx, p.OrderID); err != nil {
			return err
		}
	}
	return nil
}

// SyncStatus принудительно подтягивает статус из YooKassa.
func (s *Service) SyncStatus(ctx context.Context, paymentID uuid.UUID) (*Payment, error) {
	p, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	ykPay, err := s.yk.GetPayment(ctx, p.ExternalID)
	if err != nil {
		return nil, err
	}
	status := ykStatusToLocal(ykPay.Status)
	if status == p.Status {
		return p, nil
	}
	p, err = s.repo.UpdateStatus(ctx, p.ID, status)
	if err != nil {
		return nil, err
	}
	if status == StatusSucceeded {
		if _, err := s.orders.MarkPaid(ctx, p.OrderID); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// GetForUser возвращает платёж, если он принадлежит заказу пользователя.
func (s *Service) GetForUser(ctx context.Context, userID, paymentID uuid.UUID) (*Payment, error) {
	p, err := s.repo.GetByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	if _, err := s.orders.GetByID(ctx, p.OrderID, &userID); err != nil {
		return nil, err
	}
	return p, nil
}

// WebhookEvent — структура события от YooKassa.
type WebhookEvent struct {
	Type   string    `json:"type"`
	Event  string    `json:"event"`
	Object YKPayment `json:"object"`
}

func ykStatusToLocal(s string) string {
	switch s {
	case "succeeded":
		return StatusSucceeded
	case "canceled":
		return StatusCancelled
	case "failed":
		return StatusFailed
	default:
		return StatusPending
	}
}
