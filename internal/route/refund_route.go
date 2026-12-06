package route

import (
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"

	RefundHandler "dbobackend/internal/handler/refund"

	"github.com/gin-gonic/gin"
)

func registerRefundRoutes(
	v1 *gin.RouterGroup,
	h *RefundHandler.Handler,
	auth middleware.Authenticator,
) {
	// merchant: request dan lihat refund milik sendiri
	merchant := v1.Group("/refunds",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleMerchant)),
	)
	merchant.POST("/request", h.RequestRefund)
	merchant.GET("", h.ListRefunds)

	// admin: approve, reject, lalu process
	admin := v1.Group("/admin",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleAdmin)),
	)
	admin.POST("/refunds/:id/approve", h.ApproveRefund)
	admin.POST("/refunds/:id/reject", h.RejectRefund)
	admin.POST("/refunds/:id/status", h.ProcessRefund)
}
