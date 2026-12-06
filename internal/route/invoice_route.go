package route

import (
	InvoiceHandler "dbobackend/internal/handler/invoice"
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"

	"github.com/gin-gonic/gin"
)

func registerInvoiceRoute(v1 *gin.RouterGroup, h *InvoiceHandler.Handler, auth middleware.Authenticator) {

	merchant := v1.Group("/invoice",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleMerchant)),
	)
	merchant.POST("create", h.Create)
	merchant.GET("/list", h.List)
	merchant.POST("/update/:id", h.Update)
	merchant.GET("/detail/:id", h.Detail)

}
