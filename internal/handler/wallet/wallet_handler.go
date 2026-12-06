package wallet

import (
	walletdto "dbobackend/internal/dto/wallet"
	"dbobackend/internal/middleware"
	walletsvc "dbobackend/internal/service/wallet"

	"github.com/gin-gonic/gin"
	"github.com/helloirfanaditya/go-response"
)

type Handler struct {
	service walletsvc.WalletService
}

func NewHandler(service walletsvc.WalletService) *Handler {
	return &Handler{service: service}
}

// GetWallet godoc
// @Summary  Get my wallet balance
// @Tags     wallet
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  walletdto.WalletResponse
// @Failure  401  {object}  common.ErrorBody
// @Failure  403  {object}  common.ErrorBody
// @Router   /wallet [get]
func (h *Handler) GetWallet(c *gin.Context) {
	userID, _ := middleware.CurrentUserID(c)

	w, err := h.service.GetWallet(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, walletdto.NewWalletResponse(w))
}

// Topup godoc
// @Summary  Create PENDING topup
// @Tags     wallet
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body  body      walletdto.WalletTopupRequest  true  "Topup payload"
// @Success  200   {object}  walletdto.WalletTopupResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /wallet/topups [post]
func (h *Handler) Topup(c *gin.Context) {
	var input walletdto.WalletTopupRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	authCtx, _ := middleware.CurrentUser(c)

	t, err := h.service.Topup(c.Request.Context(), authCtx, input)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, walletdto.NewWalletTopupResponse(t))
}

// AdminProcessTopup godoc
// @Summary  Admin: resolve PENDING topup
// @Tags     admin-wallet
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body  body      walletdto.WalletSetTopupStatusRequest  true  "Topup ID and status"
// @Success  200   {object}  walletdto.WalletTopupResponse
// @Failure  401   {object}  common.ErrorBody
// @Failure  403   {object}  common.ErrorBody
// @Failure  404   {object}  common.ErrorBody
// @Failure  409   {object}  common.ErrorBody
// @Failure  422   {object}  common.ErrorBody
// @Router   /admin/wallet/topups/process [post]
func (h *Handler) AdminProcessTopup(c *gin.Context) {
	var input walletdto.WalletSetTopupStatusRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Validation(c, &input, err)
		return
	}

	t, err := h.service.AdminSetStatusTopup(c.Request.Context(), input)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, walletdto.NewWalletTopupResponse(t))
}
