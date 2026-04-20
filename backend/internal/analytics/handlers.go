package analytics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/musicstore/backend/internal/auth"
)

type Handlers struct {
	repo *Repository
	jwt  *auth.JWTManager
}

func NewHandlers(repo *Repository, jwt *auth.JWTManager) *Handlers {
	return &Handlers{repo: repo, jwt: jwt}
}

func (h *Handlers) Register(r *gin.Engine) {
	adm := r.Group("/api/v1/admin/analytics",
		auth.Middleware(h.jwt),
		auth.RequireRole(auth.RoleAdmin),
	)
	{
		adm.GET("/summary", h.summary)
		adm.GET("/revenue", h.revenue)
		adm.GET("/top-products", h.topProducts)
	}
}

func (h *Handlers) summary(c *gin.Context) {
	s, err := h.repo.Summary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handlers) revenue(c *gin.Context) {
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)
	if v := c.Query("from"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			from = t.UTC()
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'from' date (expected YYYY-MM-DD)"})
			return
		}
	}
	if v := c.Query("to"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			// Конец дня включительно: сдвигаем «to» на следующий день.
			to = t.UTC().AddDate(0, 0, 1)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'to' date (expected YYYY-MM-DD)"})
			return
		}
	}
	if !from.Before(to) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "'from' must be before 'to'"})
		return
	}
	pts, err := h.repo.Revenue(c.Request.Context(), from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if pts == nil {
		pts = []RevenuePoint{}
	}
	c.JSON(http.StatusOK, pts)
}

func (h *Handlers) topProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	items, err := h.repo.TopProducts(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if items == nil {
		items = []TopProduct{}
	}
	c.JSON(http.StatusOK, items)
}
