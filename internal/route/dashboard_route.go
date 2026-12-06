package route

import (
	DashboardHandler "dbobackend/internal/handler/dashboard"
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"

	"github.com/gin-gonic/gin"
)

func registerDashboardRoutes(v1 *gin.RouterGroup, h *DashboardHandler.Handler, auth middleware.Authenticator) {
	admin := v1.Group("/admin",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleAdmin)),
	)

	admin.GET("/dashboard", h.Dashboard)
}
