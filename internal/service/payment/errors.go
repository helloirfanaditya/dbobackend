package payment

import (
	"net/http"

	"github.com/helloirfanaditya/go-response"
)

var (
	ErrInvoiceNotFound     = response.NewError(http.StatusNotFound, "PAYMENT_INVOICE_NOT_FOUND", "invoice not found")
	ErrInvoiceNotPayable   = response.NewError(http.StatusConflict, "PAYMENT_INVOICE_NOT_PAYABLE", "invoice is not payable")
	ErrInvoiceExpired      = response.NewError(http.StatusConflict, "PAYMENT_INVOICE_EXPIRED", "invoice is past its due date")
	ErrIntentNotFound      = response.NewError(http.StatusNotFound, "PAYMENT_INTENT_NOT_FOUND", "payment intent not found")
	ErrIntentNotPending    = response.NewError(http.StatusConflict, "PAYMENT_INTENT_NOT_PENDING", "payment intent is not pending")
	ErrInvalidIntentStatus = response.NewError(http.StatusBadRequest, "PAYMENT_INVALID_STATUS", "status must be SUCCESS or FAILED")
)
