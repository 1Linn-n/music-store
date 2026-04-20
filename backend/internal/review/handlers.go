package review

import (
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
)

const (
	maxPhotoSize    = 5 * 1024 * 1024 // 5 MB
	maxPhotosPerRev = 3
)

type Handlers struct {
	repo    *Repository
	svc     *Service
	jwt     *auth.JWTManager
	storage *storage.Client
}

func NewHandlers(repo *Repository, svc *Service, jwt *auth.JWTManager, st *storage.Client) *Handlers {
	return &Handlers{repo: repo, svc: svc, jwt: jwt, storage: st}
}

func (h *Handlers) Register(r *gin.Engine) {
	// Публичный список отзывов по товару.
	r.GET("/api/v1/products/:id/reviews", h.listForProduct)

	// Для авторизованных покупателей.
	u := r.Group("/api/v1", auth.Middleware(h.jwt))
	{
		u.POST("/products/:id/reviews", h.create)
		u.GET("/reviews/my", h.listMine)
		u.POST("/reviews/:id/photos", h.uploadPhoto)
		u.DELETE("/reviews/:id", h.deleteOwn)
	}

	// Админская модерация.
	adm := r.Group("/api/v1/admin", auth.Middleware(h.jwt), auth.RequireRole(auth.RoleAdmin))
	{
		adm.GET("/reviews", h.listAll)
		adm.POST("/reviews/:id/hide", h.hide)
		adm.POST("/reviews/:id/show", h.show)
		adm.DELETE("/reviews/:id", h.adminDelete)
	}
}

func (h *Handlers) listForProduct(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.repo.List(c.Request.Context(), ListFilter{
		ProductID:   &pid,
		OnlyVisible: true,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total, "limit": limit, "offset": offset})
}

type createReq struct {
	Rating int    `json:"rating"`
	Text   string `json:"text"`
}

func (h *Handlers) create(c *gin.Context) {
	pid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	uid, _ := auth.UserIDFromContext(c)
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rating must be 1..5"})
		return
	}
	rv, err := h.svc.Create(c.Request.Context(), uid, pid, req.Rating, req.Text)
	if err != nil {
		writeReviewError(c, err)
		return
	}
	c.JSON(http.StatusCreated, rv)
}

func (h *Handlers) listMine(c *gin.Context) {
	uid, _ := auth.UserIDFromContext(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.repo.List(c.Request.Context(), ListFilter{
		UserID: &uid, Limit: limit, Offset: offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total, "limit": limit, "offset": offset})
}

func (h *Handlers) uploadPhoto(c *gin.Context) {
	if h.storage == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "photo storage not configured"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	uid, _ := auth.UserIDFromContext(c)
	rv, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		writeReviewError(c, err)
		return
	}
	if rv.UserID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "not the review author"})
		return
	}
	if len(rv.PhotoURLs) >= maxPhotosPerRev {
		c.JSON(http.StatusBadRequest, gin.H{"error": "photo limit reached"})
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required in form field 'photo'"})
		return
	}
	if file.Size > maxPhotoSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 5MB)"})
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	contentType := guessContentType(ext)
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

	key := fmt.Sprintf("%s/%s%s", rv.ID.String(), uuid.NewString(), ext)
	url, err := h.storage.Upload(c.Request.Context(), key, f, file.Size, contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "upload failed: " + err.Error()})
		return
	}
	if err := h.repo.AppendPhoto(c.Request.Context(), rv.ID, url); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *Handlers) deleteOwn(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	uid, _ := auth.UserIDFromContext(c)
	rv, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		writeReviewError(c, err)
		return
	}
	if rv.UserID != uid {
		c.JSON(http.StatusForbidden, gin.H{"error": "not the review author"})
		return
	}
	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		writeReviewError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) listAll(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	f := ListFilter{Limit: limit, Offset: offset}
	if v := c.Query("product_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.ProductID = &id
		}
	}
	if c.Query("only_visible") == "true" {
		f.OnlyVisible = true
	}
	list, total, err := h.repo.List(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total, "limit": limit, "offset": offset})
}

func (h *Handlers) hide(c *gin.Context)        { h.setHidden(c, true) }
func (h *Handlers) show(c *gin.Context)        { h.setHidden(c, false) }
func (h *Handlers) adminDelete(c *gin.Context) { h.adminDeleteImpl(c) }

func (h *Handlers) setHidden(c *gin.Context, hidden bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.SetHidden(c.Request.Context(), id, hidden); err != nil {
		writeReviewError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) adminDeleteImpl(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		writeReviewError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeReviewError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrReviewNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, ErrNotEligible):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

func guessContentType(ext string) string {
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

