package cart

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Service — бизнес-логика корзины. Работает только через Repository.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Get возвращает корзину пользователя (создаёт пустую при отсутствии).
func (s *Service) Get(ctx context.Context, userID uuid.UUID) (*View, error) {
	cart, err := s.repo.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	return buildView(items), nil
}

// AddItem добавляет товар в корзину или увеличивает количество.
func (s *Service) AddItem(ctx context.Context, userID, productID uuid.UUID, qty int) (*View, error) {
	if qty <= 0 {
		return nil, fmt.Errorf("qty must be positive")
	}
	cart, err := s.repo.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpsertItem(ctx, cart.ID, productID, qty); err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	return buildView(items), nil
}

// SetQty устанавливает количество. qty<=0 удаляет позицию.
func (s *Service) SetQty(ctx context.Context, userID, productID uuid.UUID, qty int) (*View, error) {
	cart, err := s.repo.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetItemQty(ctx, cart.ID, productID, qty); err != nil {
		if errors.Is(err, ErrItemNotFound) && qty <= 0 {
			// idempotent delete
		} else {
			return nil, err
		}
	}
	items, err := s.repo.ListItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	return buildView(items), nil
}

// RemoveItem удаляет позицию.
func (s *Service) RemoveItem(ctx context.Context, userID, productID uuid.UUID) (*View, error) {
	cart, err := s.repo.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RemoveItem(ctx, cart.ID, productID); err != nil && !errors.Is(err, ErrItemNotFound) {
		return nil, err
	}
	items, err := s.repo.ListItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	return buildView(items), nil
}

// Clear полностью очищает корзину.
func (s *Service) Clear(ctx context.Context, userID uuid.UUID) (*View, error) {
	cart, err := s.repo.GetOrCreate(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Clear(ctx, cart.ID); err != nil {
		return nil, err
	}
	return buildView(nil), nil
}

func buildView(items []ItemView) *View {
	if items == nil {
		items = []ItemView{}
	}
	total := 0.0
	qty := 0
	for _, it := range items {
		total += it.Subtotal
		qty += it.Qty
	}
	return &View{Items: items, Total: total, Quantity: qty}
}
