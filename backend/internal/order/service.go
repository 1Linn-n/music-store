package order

import (
	"context"

	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/metrics"
	"github.com/musicstore/backend/internal/notifier"
)

// Service оборачивает Repository и отправляет push-уведомления (US 3.5)
// при создании заказа и сменах статуса. Пуши — fire-and-forget, ошибки
// не ломают основной поток.
type Service struct {
	repo *Repository
	fcm  *notifier.Client
}

func NewService(repo *Repository, fcm *notifier.Client) *Service {
	return &Service{repo: repo, fcm: fcm}
}

// CreateFromCart делает заказ и шлёт пуш клиенту + складу.
func (s *Service) CreateFromCart(ctx context.Context, userID uuid.UUID, in CreateInput) (*OrderWithItems, error) {
	o, err := s.repo.CreateFromCart(ctx, userID, in)
	if err != nil {
		return nil, err
	}
	metrics.OrdersCreated.WithLabelValues(StatusPending).Inc()
	s.notifyCustomer(ctx, o.UserID, o.ID, StatusPending, "Заказ оформлен",
		"Мы получили ваш заказ и готовим к оплате.")
	s.notifyWarehouse(ctx, o.ID, "Новый заказ",
		"Поступил заказ "+o.ID.String()+" — ожидает оплату.")
	return o, nil
}

// UpdateStatus меняет статус и уведомляет клиента о переходе.
func (s *Service) UpdateStatus(ctx context.Context, id uuid.UUID, toStatus string, actorID *uuid.UUID, note string) (*Order, error) {
	o, err := s.repo.UpdateStatus(ctx, id, toStatus, actorID, note)
	if err != nil {
		return nil, err
	}
	title, body := statusMessage(toStatus, o.ID)
	if title != "" {
		s.notifyCustomer(ctx, o.UserID, o.ID, toStatus, title, body)
	}
	// Упакованный/оплаченный заказ — сигнал складу на следующий шаг.
	if toStatus == StatusPaid {
		s.notifyWarehouse(ctx, o.ID, "Заказ оплачен",
			"Заказ "+o.ID.String()+" — можно упаковывать.")
	}
	return o, nil
}

// MarkPaid — удобная обёртка для payment-service.
func (s *Service) MarkPaid(ctx context.Context, id uuid.UUID) (*Order, error) {
	return s.UpdateStatus(ctx, id, StatusPaid, nil, "payment confirmed")
}

// GetByID прокси к репозиторию (payment-service проверяет владение).
func (s *Service) GetByID(ctx context.Context, id uuid.UUID, userID *uuid.UUID) (*OrderWithItems, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *Service) notifyCustomer(ctx context.Context, userID, orderID uuid.UUID, status, title, body string) {
	if s.fcm == nil {
		return
	}
	s.fcm.SendAsync(ctx, notifier.ToUser(userID, title, body, map[string]string{
		"type":     "order_status",
		"order_id": orderID.String(),
		"status":   status,
	}))
}

func (s *Service) notifyWarehouse(ctx context.Context, orderID uuid.UUID, title, body string) {
	if s.fcm == nil {
		return
	}
	s.fcm.SendAsync(ctx, notifier.ToRole("warehouse", title, body, map[string]string{
		"type":     "warehouse_order",
		"order_id": orderID.String(),
	}))
}

// statusMessage возвращает тайтл/боди для пуша клиенту при переходе в toStatus.
// Пустой тайтл — пуш не отправляется.
func statusMessage(toStatus string, id uuid.UUID) (title, body string) {
	switch toStatus {
	case StatusPaid:
		return "Оплата прошла", "Ваш заказ оплачен и передан в обработку."
	case StatusPacked:
		return "Заказ упакован", "Заказ готов к отправке."
	case StatusShipped:
		return "Заказ отправлен", "Ожидайте доставку."
	case StatusDelivered:
		return "Заказ доставлен", "Спасибо! Оставьте отзыв на купленные товары."
	case StatusCancelled:
		return "Заказ отменён", "Заказ " + id.String() + " отменён."
	}
	return "", ""
}
