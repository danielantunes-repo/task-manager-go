package project

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/projects")
	g.GET("", h.List)
	g.POST("", h.Create)
	g.GET("/:projectID", h.Get)
	g.PATCH("/:projectID", h.Update)
	g.DELETE("/:projectID", h.Delete)
}
