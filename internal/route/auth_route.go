package route

import (
	"dbobackend/internal/middleware"

	AuthHandler "dbobackend/internal/handler/auth"

	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(v1 *gin.RouterGroup, h *AuthHandler.AuthHandler, auth middleware.Authenticator) {
	g := v1.Group("/auth")
	g.POST("/login", h.Login)
	g.POST("/register", h.Register)
	g.POST("/refresh", h.Refresh)
	g.GET("/profile", middleware.RequireAuth(auth), h.Profile)
}
