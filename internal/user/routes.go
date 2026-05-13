package user

import "github.com/gin-gonic/gin"

func RegisterPublicRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/auth")
	g.POST("/register", h.Register)
	g.POST("/login", h.Login)
}

func RegisterProtectedRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/users")
	g.GET("/me", h.GetMe)
	g.PATCH("/me", h.UpdateMe)
}
