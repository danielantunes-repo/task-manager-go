package task

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ownerID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(middleware.UserIDKey)
	id, _ := v.(uuid.UUID)
	return id
}

func (h *Handler) List(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	f := parseFilter(c)
	p := httpx.ParsePagination(c)
	items, total, err := h.svc.List(c.Request.Context(), h.ownerID(c), projectID, f, p.Limit, p.Offset())
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.List(c, items, httpx.Meta{Page: p.Page, Limit: p.Limit, Total: total})
}

func (h *Handler) Create(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("projectID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Create(c.Request.Context(), h.ownerID(c), projectID, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, r)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Get(c.Request.Context(), h.ownerID(c), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	r, err := h.svc.Update(c.Request.Context(), h.ownerID(c), id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		httpx.WriteError(c, httpx.ErrInvalidInput)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), h.ownerID(c), id); err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.NoContent(c)
}

func parseFilter(c *gin.Context) Filter {
	var f Filter
	if s := c.Query("status"); s != "" {
		st := Status(s)
		f.Status = &st
	}
	if p := c.Query("priority"); p != "" {
		pr := Priority(p)
		f.Priority = &pr
	}
	if a := c.Query("assigned_to"); a != "" {
		if id, err := uuid.Parse(a); err == nil {
			f.AssignedTo = &id
		}
	}
	return f
}
