package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/auth"
)

// Handlers регистрирует HTTP-эндпоинты catalog-service.
type Handlers struct {
	svc *Service
	jwt *auth.JWTManager
}

func NewHandlers(svc *Service, jwt *auth.JWTManager) *Handlers {
	return &Handlers{svc: svc, jwt: jwt}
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
