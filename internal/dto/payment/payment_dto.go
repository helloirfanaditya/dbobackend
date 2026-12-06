package payment

import (
	"dbobackend/internal/model"
	"time"

	"github.com/google/uuid"
)

// PaymentTokenUri binds /pay/:token. Unknown tokens are handled by the service (404).
type PaymentTokenUri struct {
	Token string `uri:"token" json:"token" binding:"required"`
}

// PaymentIntentUri binds /admin/payment-intents/:id.
type PaymentIntentUri struct {
	ID string `uri:"id" json:"id" binding:"required,uuid"`
}

type PaymentCreateIntentRequest struct {
	PaymentMethod string `json:"paymentMethod" binding:"required,oneof=WALLET VA_DUMMY EWALLET_DUMMY"`
}

type PaymentSetStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=SUCCESS FAILED"`
}

type PaymentInvoiceResponse struct {
	InvoiceNumber string    `json:"invoiceNumber"`
	Description   string    `json:"description"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	DueDate       string    `json:"dueDate"`
	CreatedAt     time.Time `json:"createdAt"`
}

type PaymentIntentResponse struct {
	ID            uuid.UUID `json:"id"`
	InvoiceID     uuid.UUID `json:"invoiceId"`
	PaymentMethod string    `json:"paymentMethod"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func NewPaymentInvoiceResponse(i *model.Invoice) PaymentInvoiceResponse {
	return PaymentInvoiceResponse{
		InvoiceNumber: i.InvoiceNumber,
		Description:   i.Description,
		Amount:        i.Amount,
		Status:        string(i.Status),
		DueDate:       i.DueDate.Format("2006-01-02"),
		CreatedAt:     i.CreatedAt,
	}
}

func NewPaymentIntentResponse(p *model.PaymentIntent) PaymentIntentResponse {
	return PaymentIntentResponse{
		ID:            p.ID,
		InvoiceID:     p.InvoiceID,
		PaymentMethod: string(p.PaymentMethod),
		Amount:        p.Amount,
		Status:        string(p.Status),
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}
