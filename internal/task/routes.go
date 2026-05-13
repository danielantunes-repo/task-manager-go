package task

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/projects/:projectID/tasks", h.List)
	rg.POST("/projects/:projectID/tasks", h.Create)
	rg.GET("/tasks/:taskID", h.Get)
	rg.PATCH("/tasks/:taskID", h.Update)
	rg.DELETE("/tasks/:taskID", h.Delete)
}
