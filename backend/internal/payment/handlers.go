package payment

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/auth"
	"github.com/musicstore/backend/internal/order"
)

type Handlers struct {
	svc *Service
	jwt *auth.JWTManager
}

func NewHandlers(svc *Service, jwt *auth.JWTManager) *Handlers {
	return &Handlers{svc: svc, jwt: jwt}
}

func (h *Handlers) Register(r *gin.Engine) {
	// Webhook открытый — yookassa дергает его извне.
	r.POST("/api/v1/payments/webhook", h.webhook)

	user := r.Group("/api/v1/payments", auth.Middleware(h.jwt))
	{
		user.POST("", h.create)
		user.GET("/:id", h.get)
		user.POST("/:id/sync", h.sync)
	}
}

type createReq struct {
	OrderID   uuid.UUID `json:"order_id" binding:"required"`
	ReturnURL string    `json:"return_url"`
}

func (h *Handlers) create(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.svc.Create(c.Request.Context(), uid, req.OrderID, req.ReturnURL)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handlers) get(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	p, err := h.svc.GetForUser(c.Request.Context(), uid, id)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handlers) sync(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	p, err := h.svc.SyncStatus(c.Request.Context(), id)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handlers) webhook(c *gin.Context) {
	var ev WebhookEvent
	if err := c.ShouldBindJSON(&ev); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.HandleWebhook(c.Request.Context(), ev); err != nil {
		writePaymentError(c, err)
		return
	}
	c.Status(http.StatusOK)
}

func writePaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrPaymentNotFound), errors.Is(err, order.ErrOrderNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrOrderNotPayable), errors.Is(err, order.ErrInvalidTransition):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
