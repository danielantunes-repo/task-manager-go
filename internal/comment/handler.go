package comment

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) userID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(middleware.UserIDKey)
	id, _ := v.(uuid.UUID)
	return id
}

func (h *Handler) List(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	p := httpx.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), h.userID(c), tid, p.Limit, p.Offset())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.List(c, items, httpx.Meta{Page: p.Page, Limit: p.Limit, Total: total})
}

func (h *Handler) Create(c *gin.Context) {
	tid, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Create(c.Request.Context(), h.userID(c), tid, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, r)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), h.userID(c), id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.NoContent(c)
}
