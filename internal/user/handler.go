package user

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/httpx"
	"github.com/dapjw/taskmanager/internal/middleware"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	resp, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.Created(c, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, resp)
}

func (h *Handler) GetMe(c *gin.Context) {
	uid, _ := c.Get(middleware.UserIDKey)
	id, _ := uid.(uuid.UUID)
	r, err := h.svc.GetMe(c.Request.Context(), id)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	uid, _ := c.Get(middleware.UserIDKey)
	id, _ := uid.(uuid.UUID)
	var req UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, mapBindErr(err))
		return
	}
	r, err := h.svc.UpdateMe(c.Request.Context(), id, req)
	if err != nil {
		httpx.WriteError(c, err)
		return
	}
	httpx.OK(c, r)
}

func mapBindErr(err error) error {
	return httpx.ErrInvalidInput
}
