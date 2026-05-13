package comment

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/tasks/:taskID/comments", h.List)
	rg.POST("/tasks/:taskID/comments", h.Create)
	rg.DELETE("/comments/:id", h.Delete)
}
