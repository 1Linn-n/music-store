package cart

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/musicstore/backend/internal/auth"
)

type Handlers struct {
	svc *Service
	jwt *auth.JWTManager
}

func NewHandlers(svc *Service, jwt *auth.JWTManager) *Handlers {
	return &Handlers{svc: svc, jwt: jwt}
}

func (h *Handlers) Register(r *gin.Engine) {
	g := r.Group("/api/v1/cart", auth.Middleware(h.jwt))
	{
		g.GET("", h.getCart)
		g.POST("/items", h.addItem)
		g.PATCH("/items/:product_id", h.setQty)
		g.DELETE("/items/:product_id", h.removeItem)
		g.DELETE("", h.clear)
	}
}

func (h *Handlers) getCart(c *gin.Context) {
	uid, ok := auth.UserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
	}
	view, err := h.svc.Get(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, view)
}

type addItemReq struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	Qty       int       `json:"qty" binding:"required,min=1"`
}

func (h *Handlers) addItem(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	var req addItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	view, err := h.svc.AddItem(c.Request.Context(), uid, req.ProductID, req.Qty)
	if err != nil {
		writeCartError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

type setQtyReq struct {
	Qty int `json:"qty" binding:"required"`
}

func (h *Handlers) setQty(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req setQtyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	view, err := h.svc.SetQty(c.Request.Context(), uid, productID, req.Qty)
	if err != nil {
		writeCartError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handlers) removeItem(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	view, err := h.svc.RemoveItem(c.Request.Context(), uid, productID)
	if err != nil {
		writeCartError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handlers) clear(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	view, err := h.svc.Clear(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, view)
}

func writeCartError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrItemNotFound), errors.Is(err, ErrCartNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrProductNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
