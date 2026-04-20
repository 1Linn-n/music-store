package order

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/auth"
)

type Handlers struct {
	repo *Repository
	svc  *Service
	jwt  *auth.JWTManager
}

func NewHandlers(repo *Repository, svc *Service, jwt *auth.JWTManager) *Handlers {
	return &Handlers{repo: repo, svc: svc, jwt: jwt}
}

func (h *Handlers) Register(r *gin.Engine) {
	// Покупатели: свои заказы.
	user := r.Group("/api/v1/orders", auth.Middleware(h.jwt))
	{
		user.GET("", h.listMine)
		user.POST("", h.create)
		user.GET("/:id", h.getOne)
		user.POST("/:id/cancel", h.cancel)
	}
	// Админы и склад: все заказы и смена статуса.
	admin := r.Group("/api/v1/admin/orders",
		auth.Middleware(h.jwt), auth.RequireRole(auth.RoleAdmin, auth.RoleWarehouse))
	{
		admin.GET("", h.listAll)
		admin.GET("/:id", h.getAny)
		admin.PATCH("/:id/status", h.updateStatus)
	}
}

type createReq struct {
	DeliveryMethod  string          `json:"delivery_method"`
	DeliveryAddress json.RawMessage `json:"delivery_address"`
	CustomerName    string          `json:"customer_name"`
	CustomerPhone   string          `json:"customer_phone"`
	Notes           string          `json:"notes"`
}

func (h *Handlers) create(c *gin.Context) {
	uid, ok := auth.UserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	o, err := h.svc.CreateFromCart(c.Request.Context(), uid, CreateInput{
		DeliveryMethod:  req.DeliveryMethod,
		DeliveryAddress: req.DeliveryAddress,
		CustomerName:    req.CustomerName,
		CustomerPhone:   req.CustomerPhone,
		Notes:           req.Notes,
	})
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, o)
}

func (h *Handlers) listMine(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	f := ListFilter{UserID: &uid}
	f.Status = c.Query("status")
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	f.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))
	orders, total, err := h.repo.List(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items": orders, "total": total, "limit": f.Limit, "offset": f.Offset,
	})
}

func (h *Handlers) getOne(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	o, err := h.repo.GetByID(c.Request.Context(), id, &uid)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *Handlers) cancel(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	// Проверяем владение
	if _, err := h.repo.GetByID(c.Request.Context(), id, &uid); err != nil {
		writeOrderError(c, err)
		return
	}
	o, err := h.svc.UpdateStatus(c.Request.Context(), id, StatusCancelled, &uid, "cancelled by customer")
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *Handlers) listAll(c *gin.Context) {
	f := ListFilter{}
	f.Status = c.Query("status")
	if v := c.Query("user_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.UserID = &id
		}
	}
	f.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	f.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))
	orders, total, err := h.repo.List(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items": orders, "total": total, "limit": f.Limit, "offset": f.Offset,
	})
}

func (h *Handlers) getAny(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	o, err := h.repo.GetByID(c.Request.Context(), id, nil)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	logs, err := h.repo.StatusLog(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": o, "status_log": logs})
}

type updateStatusReq struct {
	Status string `json:"status" binding:"required"`
	Note   string `json:"note"`
}

func (h *Handlers) updateStatus(c *gin.Context) {
	actor, _ := auth.UserIDFromContext(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req updateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	o, err := h.svc.UpdateStatus(c.Request.Context(), id, req.Status, &actor, req.Note)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	c.JSON(http.StatusOK, o)
}

func writeOrderError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrOrderNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrEmptyCart), errors.Is(err, ErrInsufficientStock),
		errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrProductInactive):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
