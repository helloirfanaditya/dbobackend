package route

import (
	"dbobackend/internal/config"
	"dbobackend/internal/platform/database"

	AuthHandler "dbobackend/internal/handler/auth"
	DashboardHandler "dbobackend/internal/handler/dashboard"
	InvoiceHandler "dbobackend/internal/handler/invoice"
	PaymentHandler "dbobackend/internal/handler/payment"
	RefundHandler "dbobackend/internal/handler/refund"
	WalletHandler "dbobackend/internal/handler/wallet"

	AuthRepo "dbobackend/internal/repository/auth"
	DashboardRepo "dbobackend/internal/repository/dashboard"
	InvoiceRepo "dbobackend/internal/repository/invoice"
	PaymentRepo "dbobackend/internal/repository/payment"
	RefundRepo "dbobackend/internal/repository/refund"
	TopupRepo "dbobackend/internal/repository/topup"
	TransRepo "dbobackend/internal/repository/transaction"
	WalletRepo "dbobackend/internal/repository/wallet"

	AuthSvc "dbobackend/internal/service/auth"
	dashboardSvc "dbobackend/internal/service/dashboard"
	InvoiceSvc "dbobackend/internal/service/invoice"
	PaymentSvc "dbobackend/internal/service/payment"
	RefundSvc "dbobackend/internal/service/refund"
	WalletSvc "dbobackend/internal/service/wallet"

	"github.com/gin-gonic/gin"
	"github.com/gookit/slog"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// RegisterRoutes is the composition root: it builds repositories, services,
// and handlers, then delegates route registration to each domain.
func RegisterRoutes(r *gin.Engine, db *gorm.DB, redisClient *redis.Client, cfg *config.Config, log *slog.Logger) {
	v1 := r.Group("/api/v1")

	// platform
	txManager := database.NewTxManager(db)

	sessionRepo := AuthRepo.NewRedisSessionRepository(redisClient)
	profileCache := AuthRepo.NewRedisProfileCache(redisClient)

	authRepo := AuthRepo.NewAuthRepository(db)
	topupRepo := TopupRepo.NewTopupRepository(db)
	transRepo := TransRepo.NewTransactionRepository(db)
	walletRepo := WalletRepo.NewWalletRepository(db)
	invoiceRepo := InvoiceRepo.NewInvoiceRepository(db)
	paymentRepo := PaymentRepo.NewPaymentRepository(db)
	refundRepo := RefundRepo.NewRefundRepository(db)
	dashboardRepo := DashboardRepo.NewDashboardRepository(db)

	authSvc := AuthSvc.NewAuthService(authRepo, sessionRepo, profileCache, cfg.JWT)
	walletSvc := WalletSvc.NewWalletService(walletRepo, topupRepo, transRepo, txManager)
	invoiceSvc := InvoiceSvc.NewInvoiceService(invoiceRepo, log)
	paymentSvc := PaymentSvc.NewPaymentService(invoiceRepo, paymentRepo, walletSvc, txManager, log)
	refundSvc := RefundSvc.NewRefundService(refundRepo, paymentRepo, invoiceRepo, walletSvc, txManager, log)
	dashboardSvc := dashboardSvc.NewDashboardService(dashboardRepo)

	// handlers
	authH := AuthHandler.NewAuthHandler(authSvc)
	walletH := WalletHandler.NewHandler(walletSvc)
	invoiceH := InvoiceHandler.NewHandler(invoiceSvc)
	paymentH := PaymentHandler.NewHandler(paymentSvc)
	refundH := RefundHandler.NewHandler(refundSvc)
	dashboardH := DashboardHandler.NewHandler(dashboardSvc)

	// routes per domain
	registerAuthRoutes(v1, authH, authSvc)
	registerWalletRoutes(v1, walletH, authSvc)
	registerInvoiceRoute(v1, invoiceH, authSvc)
	registerPaymentRoutes(v1, paymentH, authSvc)
	registerRefundRoutes(v1, refundH, authSvc)
	registerDashboardRoutes(v1, dashboardH, authSvc)

	// TODO: invoice, payment, refund, admin dashboard
}
