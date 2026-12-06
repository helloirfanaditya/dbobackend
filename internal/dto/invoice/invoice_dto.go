package invoice

import (
	"dbobackend/internal/model"
	"time"

	"github.com/google/uuid"
)

type InvoiceUri struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type UpdateInvoiceRequest struct {
	DueDate     *string `json:"dueDate" binding:"required,datetime=2006-01-02"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

type InvoiceListQuery struct {
	Status *string `form:"status"`
	Search *string `form:"search"`
	Page   int     `form:"page,default=1" binding:"min=1"`
	Limit  int     `form:"limit,default=10" binding:"min=1,max=100"`
}

type InvoiceCreateRequest struct {
	Description string  `json:"description" binding:"omitempty,max=255"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	DueDate     string  `json:"dueDate" binding:"required,datetime=2006-01-02"`
}

type InvoiceResponse struct {
	ID            uuid.UUID `json:"id"`
	InvoiceNumber string    `json:"invoiceNumber"`
	Description   string    `json:"description"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	DueDate       string    `json:"dueDate"`
	PaymentToken  string    `json:"paymentToken"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt,omitzero"`
}

func NewInvoiceResponse(i *model.Invoice) InvoiceResponse {
	return InvoiceResponse{
		ID:            i.ID,
		InvoiceNumber: i.InvoiceNumber,
		Description:   i.Description,
		Amount:        i.Amount,
		Status:        string(i.Status),
		DueDate:       i.DueDate.Format("2006-01-02"),
		PaymentToken:  i.PaymentToken,
		CreatedAt:     i.CreatedAt,
		UpdatedAt:     i.UpdatedAt,
	}
}

func NewInvoicesResponse(rows []model.Invoice) []InvoiceResponse {
	out := make([]InvoiceResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, InvoiceResponse{
			ID:            r.ID,
			InvoiceNumber: r.InvoiceNumber,
			Description:   r.Description,
			Amount:        r.Amount,
			Status:        string(r.Status),
			DueDate:       r.DueDate.Format("2006-01-02"),
			PaymentToken:  r.PaymentToken,
			CreatedAt:     r.CreatedAt,
		})
	}

	return out
}
