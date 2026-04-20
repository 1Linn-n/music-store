package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// IndexName — индекс Elasticsearch для товаров.
const IndexName = "products"

// ESSearch — обёртка над go-elasticsearch клиентом.
type ESSearch struct {
	cli *elasticsearch.Client
}

// NewESSearch подключается к Elasticsearch. Nil возвращается если URL пустой
// — сервис продолжит работу с PG-поиском.
func NewESSearch(url string) (*ESSearch, error) {
	if url == "" {
		return nil, nil
	}
	cli, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	if err != nil {
		return nil, err
	}
	return &ESSearch{cli: cli}, nil
}

// EnsureIndex создаёт индекс с мэппингом, если его ещё нет.
func (s *ESSearch) EnsureIndex(ctx context.Context) error {
	if s == nil {
		return nil
	}
	resp, err := s.cli.Indices.Exists([]string{IndexName}, s.cli.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	body := `{
		"mappings": {
			"properties": {
				"name":        {"type": "text", "analyzer": "standard"},
				"brand":       {"type": "keyword"},
				"description": {"type": "text"},
				"sku":         {"type": "keyword"},
				"category_id": {"type": "keyword"},
				"price":       {"type": "double"},
				"stock":       {"type": "integer"},
				"active":      {"type": "boolean"}
			}
		}
	}`
	r, err := s.cli.Indices.Create(IndexName,
		s.cli.Indices.Create.WithContext(ctx),
		s.cli.Indices.Create.WithBody(strings.NewReader(body)),
	)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.IsError() {
		b, _ := io.ReadAll(r.Body)
		return fmt.Errorf("create index: %s", string(b))
	}
	log.Info().Str("index", IndexName).Msg("elasticsearch index created")
	return nil
}

// IndexProduct — upsert одного товара.
func (s *ESSearch) IndexProduct(ctx context.Context, p *Product) error {
	if s == nil {
		return nil
	}
	buf, err := json.Marshal(map[string]any{
		"id":          p.ID.String(),
		"category_id": p.CategoryID.String(),
		"sku":         p.SKU,
		"name":        p.Name,
		"brand":       p.Brand,
		"description": p.Description,
		"price":       p.Price,
		"stock":       p.Stock,
		"active":      p.Active,
	})
	if err != nil {
		return err
	}
	r, err := s.cli.Index(IndexName, bytes.NewReader(buf),
		s.cli.Index.WithContext(ctx),
		s.cli.Index.WithDocumentID(p.ID.String()),
		s.cli.Index.WithRefresh("false"),
	)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.IsError() {
		b, _ := io.ReadAll(r.Body)
		return fmt.Errorf("index doc: %s", string(b))
	}
	return nil
}

// DeleteProduct удаляет документ из индекса.
func (s *ESSearch) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	if s == nil {
		return nil
	}
	r, err := s.cli.Delete(IndexName, id.String(), s.cli.Delete.WithContext(ctx))
	if err != nil {
		return err
	}
	r.Body.Close()
	return nil
}

// ReindexAll переиндексирует все товары из БД (вызывается при старте сервиса,
// если индекс пуст или только что создан). Передаётся список товаров.
func (s *ESSearch) ReindexAll(ctx context.Context, products []Product) error {
	if s == nil || len(products) == 0 {
		return nil
	}
	var buf bytes.Buffer
	for i := range products {
		p := &products[i]
		meta := fmt.Sprintf(`{"index":{"_index":%q,"_id":%q}}`, IndexName, p.ID.String())
		doc, err := json.Marshal(map[string]any{
			"id": p.ID.String(), "category_id": p.CategoryID.String(),
			"sku": p.SKU, "name": p.Name, "brand": p.Brand,
			"description": p.Description, "price": p.Price,
			"stock": p.Stock, "active": p.Active,
		})
		if err != nil {
			return err
		}
		buf.WriteString(meta)
		buf.WriteByte('\n')
		buf.Write(doc)
		buf.WriteByte('\n')
	}
	r, err := s.cli.Bulk(bytes.NewReader(buf.Bytes()),
		s.cli.Bulk.WithContext(ctx),
		s.cli.Bulk.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.IsError() {
		b, _ := io.ReadAll(r.Body)
		return fmt.Errorf("bulk: %s", string(b))
	}
	return nil
}

// Search возвращает список ID совпавших товаров в порядке релевантности.
func (s *ESSearch) Search(ctx context.Context, f ListFilter) ([]uuid.UUID, int, error) {
	if s == nil {
		return nil, 0, nil
	}
	musts := []map[string]any{
		{"multi_match": map[string]any{
			"query":  f.Query,
			"fields": []string{"name^3", "brand^2", "description"},
			"fuzziness": "AUTO",
		}},
	}
	filters := []map[string]any{}
	if f.OnlyActive {
		filters = append(filters, map[string]any{"term": map[string]any{"active": true}})
	}
	if f.CategoryID != nil {
		filters = append(filters, map[string]any{"term": map[string]any{"category_id": f.CategoryID.String()}})
	}
	if f.Brand != "" {
		filters = append(filters, map[string]any{"term": map[string]any{"brand": f.Brand}})
	}
	if f.MinPrice != nil || f.MaxPrice != nil {
		rng := map[string]any{}
		if f.MinPrice != nil {
			rng["gte"] = *f.MinPrice
		}
		if f.MaxPrice != nil {
			rng["lte"] = *f.MaxPrice
		}
		filters = append(filters, map[string]any{"range": map[string]any{"price": rng}})
	}

	size := f.Limit
	if size <= 0 || size > 100 {
		size = 20
	}
	from := f.Offset
	if from < 0 {
		from = 0
	}

	query := map[string]any{
		"from":    from,
		"size":    size,
		"_source": false,
		"query": map[string]any{
			"bool": map[string]any{
				"must":   musts,
				"filter": filters,
			},
		},
	}
	body, _ := json.Marshal(query)
	r, err := s.cli.Search(
		s.cli.Search.WithContext(ctx),
		s.cli.Search.WithIndex(IndexName),
		s.cli.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, 0, err
	}
	defer r.Body.Close()
	if r.IsError() {
		b, _ := io.ReadAll(r.Body)
		return nil, 0, fmt.Errorf("search: %s", string(b))
	}
	var parsed struct {
		Hits struct {
			Total struct {
				Value int `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID string `json:"_id"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(r.Body).Decode(&parsed); err != nil {
		return nil, 0, err
	}
	ids := make([]uuid.UUID, 0, len(parsed.Hits.Hits))
	for _, h := range parsed.Hits.Hits {
		id, err := uuid.Parse(h.ID)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}
	return ids, parsed.Hits.Total.Value, nil
}
