package notification

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	u := r.Group("/api/v1/notifications", auth.Middleware(h.jwt))
	{
		u.GET("/my", h.listMine)
		u.GET("/unread-count", h.unreadCount)
		u.POST("/:id/read", h.markRead)
		u.POST("/read-all", h.markAllRead)
	}
	// Служебный endpoint — вызывается только fcm-mock внутри докер-сети.
	// Защиты нет: nginx не проксирует /internal/* наружу.
	r.POST("/internal/notifications", h.internalCreate)
}

func (h *Handlers) listMine(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	unread := c.Query("unread") == "true"
	list, total, err := h.repo.List(c.Request.Context(), ListFilter{
		UserID: uid, Unread: unread, Limit: limit, Offset: offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total, "limit": limit, "offset": offset})
}

func (h *Handlers) unreadCount(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	n, err := h.repo.UnreadCount(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread": n})
}

func (h *Handlers) markRead(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.MarkRead(c.Request.Context(), id, uid); err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) markAllRead(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	n, err := h.repo.MarkAllRead(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"marked": n})
}

func (h *Handlers) internalCreate(c *gin.Context) {
	var in CreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if in.UserID == uuid.Nil || in.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id and title required"})
		return
	}
	n, err := h.repo.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, n)
}
