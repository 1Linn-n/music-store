package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// Service объединяет PG-репо и ES-поиск. При ошибке ES — fallback на PG.
type Service struct {
	repo *Repository
	es   *ESSearch
}

func NewService(repo *Repository, es *ESSearch) *Service {
	return &Service{repo: repo, es: es}
}

// BootstrapIndex создаёт индекс и, если список товаров не пуст, переиндексирует.
// Вызывается однократно при старте сервиса.
func (s *Service) BootstrapIndex(ctx context.Context) error {
	if s.es == nil {
		return nil
	}
	if err := s.es.EnsureIndex(ctx); err != nil {
		return err
	}
	products, _, err := s.repo.ListProducts(ctx, ListFilter{Limit: 100, OnlyActive: false})
	if err != nil {
		return err
	}
	return s.es.ReindexAll(ctx, products)
}

func (s *Service) ListCategories(ctx context.Context) ([]Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, c *Category) error {
	return s.repo.CreateCategory(ctx, c)
}

func (s *Service) GetProduct(ctx context.Context, id uuid.UUID) (*Product, error) {
	return s.repo.GetProduct(ctx, id)
}

// ListProducts: если задан Query и ES доступен — ищем через ES и забираем записи по ID.
// Иначе — фильтруем в PG.
func (s *Service) ListProducts(ctx context.Context, f ListFilter) ([]Product, int, error) {
	if f.Query != "" && s.es != nil {
		ids, total, err := s.es.Search(ctx, f)
		if err != nil {
			log.Warn().Err(err).Msg("es search failed, fallback to pg")
		} else {
			products, err := s.repo.GetProductsByIDs(ctx, ids)
			if err != nil {
				return nil, 0, err
			}
			// Сохраняем порядок, который дал ES (релевантность).
			order := make(map[uuid.UUID]int, len(ids))
			for i, id := range ids {
				order[id] = i
			}
			sorted := make([]Product, len(products))
			copy(sorted, products)
			sortByRank(sorted, order)
			return sorted, total, nil
		}
	}
	return s.repo.ListProducts(ctx, f)
}

func (s *Service) CreateProduct(ctx context.Context, p *Product) error {
	if err := s.repo.CreateProduct(ctx, p); err != nil {
		return err
	}
	if err := s.es.IndexProduct(ctx, p); err != nil {
		log.Warn().Err(err).Str("product_id", p.ID.String()).Msg("es index failed")
	}
	return nil
}

func (s *Service) UpdateProduct(ctx context.Context, p *Product) error {
	if err := s.repo.UpdateProduct(ctx, p); err != nil {
		return err
	}
	if err := s.es.IndexProduct(ctx, p); err != nil {
		log.Warn().Err(err).Str("product_id", p.ID.String()).Msg("es index failed")
	}
	return nil
}

// AppendImage добавляет URL в массив картинок товара и переиндексирует его.
func (s *Service) AppendImage(ctx context.Context, id uuid.UUID, url string) ([]string, error) {
	urls, err := s.repo.AppendImage(ctx, id, url)
	if err != nil {
		return nil, err
	}
	s.reindexSilently(ctx, id)
	return urls, nil
}

// ReplaceImages заменяет массив целиком (нужно для reorder).
func (s *Service) ReplaceImages(ctx context.Context, id uuid.UUID, urls []string) ([]string, error) {
	out, err := s.repo.ReplaceImages(ctx, id, urls)
	if err != nil {
		return nil, err
	}
	s.reindexSilently(ctx, id)
	return out, nil
}

// RemoveImage убирает URL из массива картинок.
func (s *Service) RemoveImage(ctx context.Context, id uuid.UUID, url string) ([]string, error) {
	out, err := s.repo.RemoveImage(ctx, id, url)
	if err != nil {
		return nil, err
	}
	s.reindexSilently(ctx, id)
	return out, nil
}

// reindexSilently подтягивает товар заново и пушит в ES, глотая ошибку.
// Используется после манипуляций с image_urls, чтобы ES не отставал от PG.
func (s *Service) reindexSilently(ctx context.Context, id uuid.UUID) {
	if s.es == nil {
		return
	}
	p, err := s.repo.GetProduct(ctx, id)
	if err != nil {
		return
	}
	if err := s.es.IndexProduct(ctx, p); err != nil {
		log.Warn().Err(err).Str("product_id", id.String()).Msg("es reindex failed")
	}
}

func (s *Service) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeleteProduct(ctx, id); err != nil {
		return err
	}
	if err := s.es.DeleteProduct(ctx, id); err != nil {
		log.Warn().Err(err).Str("product_id", id.String()).Msg("es delete failed")
	}
	return nil
}

func sortByRank(in []Product, rank map[uuid.UUID]int) {
	for i := 1; i < len(in); i++ {
		for j := i; j > 0 && rank[in[j].ID] < rank[in[j-1].ID]; j-- {
			in[j], in[j-1] = in[j-1], in[j]
		}
	}
}
