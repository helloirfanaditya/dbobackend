package invoice

import (
	"net/http"

	"github.com/helloirfanaditya/go-response"
)

var (
	ErrInvoiceNotFound    = response.NewError(http.StatusNotFound, "INVOICE_NOT_FOUND", "invoice not found")
	ErrInvalidAmount      = response.NewError(http.StatusBadRequest, "INVOICE_INVALID_AMOUNT", "amount must be greater than zero")
	ErrInvalidDueDate     = response.NewError(http.StatusBadRequest, "INVOICE_INVALID_DUE_DATE", "due date must not be in the past")
	ErrStatusIsNotPending = response.NewError(http.StatusBadRequest, "INVOICE_IS_NOT_PENDING", "cannot update invoice")
	ErrNotPayable         = response.NewError(http.StatusBadRequest, "NOT_PAYABLE", "is not payable")
)
