package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/auth"
	"github.com/musicstore/backend/internal/storage"
	"github.com/rs/zerolog/log"
)

const (
	maxProductImageSize = 5 * 1024 * 1024 // 5 MB
	maxProductImages    = 8
)

// Handlers регистрирует HTTP-эндпоинты catalog-service.
type Handlers struct {
	svc     *Service
	jwt     *auth.JWTManager
	storage *storage.Client
}

func NewHandlers(svc *Service, jwt *auth.JWTManager, st *storage.Client) *Handlers {
	return &Handlers{svc: svc, jwt: jwt, storage: st}
}

func (h *Handlers) Register(r *gin.Engine) {
	public := r.Group("/api/v1")
	{
		public.GET("/categories", h.listCategories)
		public.GET("/products", h.listProducts)
		public.GET("/products/:id", h.getProduct)
	}
	admin := r.Group("/api/v1", auth.Middleware(h.jwt), auth.RequireRole(auth.RoleAdmin))
	{
		admin.POST("/categories", h.createCategory)
		admin.POST("/products", h.createProduct)
		admin.PUT("/products/:id", h.updateProduct)
		admin.DELETE("/products/:id", h.deleteProduct)
		admin.POST("/admin/products/:id/images", h.uploadImage)
		admin.PUT("/admin/products/:id/images", h.reorderImages)
		admin.DELETE("/admin/products/:id/images", h.deleteImage)
	}
}

func (h *Handlers) listCategories(c *gin.Context) {
	cats, err := h.svc.ListCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"categories": cats})
}

type categoryReq struct {
	ParentID *uuid.UUID `json:"parent_id"`
	Name     string     `json:"name" binding:"required"`
	Slug     string     `json:"slug" binding:"required"`
}

func (h *Handlers) createCategory(c *gin.Context) {
	var req categoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cat := &Category{ParentID: req.ParentID, Name: req.Name, Slug: req.Slug}
	if err := h.svc.CreateCategory(c.Request.Context(), cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, cat)
}

func (h *Handlers) listProducts(c *gin.Context) {
	f := ListFilter{OnlyActive: true}
	f.Query = c.Query("q")
	f.Brand = c.Query("brand")
	if v := c.Query("category_id"); v != "" {
		id, err := uuid.Parse(v)
		if err == nil {
			f.CategoryID = &id
		}
	}
	if v := c.Query("min_price"); v != "" {
		if x, err := strconv.ParseFloat(v, 64); err == nil {
			f.MinPrice = &x
		}
	}
	if v := c.Query("max_price"); v != "" {
		if x, err := strconv.ParseFloat(v, 64); err == nil {
			f.MaxPrice = &x
		}
	}
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	f.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))
	f.SortBy = c.DefaultQuery("sort", "created_at")
	f.SortDesc = c.Query("order") != "asc"

	products, total, err := h.svc.ListProducts(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":  products,
		"total":  total,
		"limit":  f.Limit,
		"offset": f.Offset,
	})
}

func (h *Handlers) getProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	p, err := h.svc.GetProduct(c.Request.Context(), id)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

type productReq struct {
	CategoryID  uuid.UUID       `json:"category_id" binding:"required"`
	SKU         string          `json:"sku" binding:"required"`
	Name        string          `json:"name" binding:"required"`
	Brand       string          `json:"brand"`
	Description string          `json:"description"`
	Price       float64         `json:"price"`
	Stock       int             `json:"stock"`
	ImageURLs   []string        `json:"image_urls"`
	Attrs       json.RawMessage `json:"attrs"`
	Active      *bool           `json:"active"`
}

func (h *Handlers) createProduct(c *gin.Context) {
	var req productReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p := reqToProduct(req)
	if err := h.svc.CreateProduct(c.Request.Context(), &p); err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handlers) updateProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req productReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p := reqToProduct(req)
	p.ID = id
	if err := h.svc.UpdateProduct(c.Request.Context(), &p); err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handlers) deleteProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	if err := h.svc.DeleteProduct(c.Request.Context(), id); err != nil {
		writeCatalogError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) uploadImage(c *gin.Context) {
	if h.storage == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "image storage not configured"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	p, err := h.svc.GetProduct(c.Request.Context(), id)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	if len(p.ImageURLs) >= maxProductImages {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image limit reached"})
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required in form field 'photo'"})
		return
	}
	if file.Size > maxProductImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 5MB)"})
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	contentType := guessImageType(ext)
	if contentType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only jpeg/png/webp allowed"})
		return
	}

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot read uploaded file"})
		return
	}
	defer f.Close()

	key := fmt.Sprintf("%s/%s%s", id.String(), uuid.NewString(), ext)
	url, err := h.storage.Upload(c.Request.Context(), key, f, file.Size, contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "upload failed: " + err.Error()})
		return
	}
	urls, err := h.svc.AppendImage(c.Request.Context(), id, url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url, "urls": urls})
}

type reorderReq struct {
	URLs []string `json:"urls"`
}

func (h *Handlers) reorderImages(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req reorderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	current, err := h.svc.GetProduct(c.Request.Context(), id)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	// Гарантируем, что новый массив — это перестановка/подмножество текущего.
	allowed := make(map[string]struct{}, len(current.ImageURLs))
	for _, u := range current.ImageURLs {
		allowed[u] = struct{}{}
	}
	for _, u := range req.URLs {
		if _, ok := allowed[u]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "url not in current image set: " + u})
			return
		}
	}
	urls, err := h.svc.ReplaceImages(c.Request.Context(), id, req.URLs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

type deleteImageReq struct {
	URL string `json:"url"`
}

func (h *Handlers) deleteImage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req deleteImageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}
	urls, err := h.svc.RemoveImage(c.Request.Context(), id, req.URL)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	// Best-effort удаление объекта в MinIO — ошибка не блокирует запрос.
	if h.storage != nil {
		if err := h.storage.DeleteByURL(c.Request.Context(), req.URL); err != nil {
			log.Warn().Err(err).Str("url", req.URL).Msg("minio delete failed")
		}
	}
	c.JSON(http.StatusOK, gin.H{"urls": urls})
}

func guessImageType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return ""
	}
}

func reqToProduct(r productReq) Product {
	active := true
	if r.Active != nil {
		active = *r.Active
	}
	if r.Attrs == nil {
		r.Attrs = json.RawMessage(`{}`)
	}
	if r.ImageURLs == nil {
		r.ImageURLs = []string{}
	}
	return Product{
		CategoryID:  r.CategoryID,
		SKU:         r.SKU,
		Name:        r.Name,
		Brand:       r.Brand,
		Description: r.Description,
		Price:       r.Price,
		Stock:       r.Stock,
		ImageURLs:   r.ImageURLs,
		Attrs:       r.Attrs,
		Active:      active,
	}
}

func writeCatalogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrProductNotFound), errors.Is(err, ErrCategoryNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrSKUTaken):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
