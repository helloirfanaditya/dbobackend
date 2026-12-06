package route

import (
	"dbobackend/internal/middleware"
	"dbobackend/internal/model"

	WalletHandler "dbobackend/internal/handler/wallet"

	"github.com/gin-gonic/gin"
)

func registerWalletRoutes(v1 *gin.RouterGroup, h *WalletHandler.Handler, auth middleware.Authenticator) {
	// merchant
	merchant := v1.Group("/wallet",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleMerchant)),
	)
	merchant.GET("", h.GetWallet)
	merchant.POST("/topups", h.Topup)

	// admin
	admin := v1.Group("/admin",
		middleware.RequireAuth(auth),
		middleware.GrantRole(string(model.UserRoleAdmin)),
	)

	admin.POST("/wallet/topups/process", h.AdminProcessTopup)
}
