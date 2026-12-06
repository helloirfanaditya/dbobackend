package route

import (
	PaymentHandler "dbobackend/internal/handler/payment"
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"

	"github.com/gin-gonic/gin"
)

func registerPaymentRoutes(
	v1 *gin.RouterGroup,
	h *PaymentHandler.Handler,
	auth middleware.Authenticator,
) {
	// public: payer tidak login, akses lewat payment token
	pay := v1.Group("/pay")
	pay.GET("/:token", h.GetInvoice)
	pay.POST("/:token/intents", h.CreateIntent)

	admin := v1.Group("/admin",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleAdmin)))

	admin.POST("/payment-intents/:id/status", h.SetIntentStatus)
}
