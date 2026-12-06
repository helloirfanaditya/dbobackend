package refund

import (
	"net/http"

	"github.com/helloirfanaditya/go-response"
)

var (
	ErrRefundNotFound       = response.NewError(http.StatusNotFound, "REFUND_NOT_FOUND", "refund not found")
	ErrIntentNotFound       = response.NewError(http.StatusNotFound, "REFUND_PAYMENT_NOT_FOUND", "payment not found")
	ErrIntentNotRefundable  = response.NewError(http.StatusConflict, "REFUND_PAYMENT_NOT_REFUNDABLE", "only a successful payment can be refunded")
	ErrRefundExceedsPayment = response.NewError(http.StatusBadRequest, "REFUND_EXCEEDS_PAYMENT", "refund amount exceeds the payment amount")
	ErrRefundInvalidState   = response.NewError(http.StatusConflict, "REFUND_INVALID_STATE", "refund is not in a valid state for this action")
	ErrInvalidRefundStatus  = response.NewError(http.StatusBadRequest, "REFUND_INVALID_STATUS", "status must be SUCCESS or FAILED")
	ErrInvoiceNotFound      = response.NewError(http.StatusNotFound, "REFUND_INVOICE_NOT_FOUND", "invoice not found")
	ErrRefundAlreadyExists  = response.NewError(http.StatusConflict, "REFUND_ALREADY_EXISTS", "this payment already has an active refund")
)
