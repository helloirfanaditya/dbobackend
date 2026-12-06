package wallet

import (
	"net/http"

	"github.com/helloirfanaditya/go-response"
)

var (
	ErrWalletTopupIsNotPending = response.NewError(http.StatusNotFound, "WALLET_TOPUP_IS_NOT_PENDING", "wallet topup is not pending")
	ErrWalletNotFound          = response.NewError(http.StatusNotFound, "WALLET_NOT_FOUND", "wallet not found")
	ErrTopupNotFound           = response.NewError(http.StatusNotFound, "WALLET_TOPUP_NOT_FOUND", "topup not found")
	ErrTopupNotPending         = response.NewError(http.StatusBadRequest, "WALLET_TOPUP_NOT_PENDING", "topup is not pending")
	ErrInvalidTopupStatus      = response.NewError(http.StatusBadRequest, "WALLET_INVALID_TOPUP_STATUS", "status must be SUCCESS or FAILED")
	ErrInvalidAmount           = response.NewError(http.StatusBadRequest, "WALLET_INVALID_AMOUNT", "amount must be greater than zero")
	ErrInsufficientBalance     = response.NewError(http.StatusBadRequest, "WALLET_INSUFFICIENT_BALANCE", "insufficient balance")
)
