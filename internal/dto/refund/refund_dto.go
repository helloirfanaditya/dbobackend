package refund

import (
	"time"

	"dbobackend/internal/model"

	"github.com/google/uuid"
)

type RefundUri struct {
	ID string `uri:"id" json:"id" binding:"required,uuid"`
}

type RefundRequestRequest struct {
	InvoiceID string `json:"invoiceId" binding:"required,uuid"`
	Reason    string `json:"reason" binding:"omitempty,max=255"`
}

type RefundProcessRequest struct {
	Status string `json:"status" binding:"required,oneof=SUCCESS FAILED"`
}

type RefundListQuery struct {
	Page    int `form:"page,default=1" binding:"min=1"`
	PerPage int `form:"perPage,default=10" binding:"min=1,max=100"`
}

type RefundResponse struct {
	ID              uuid.UUID `json:"id"`
	PaymentIntentID uuid.UUID `json:"paymentIntentId"`
	Amount          float64   `json:"amount"`
	Reason          string    `json:"reason"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func NewRefundResponse(r *model.Refund) RefundResponse {
	return RefundResponse{
		ID:              r.ID,
		PaymentIntentID: r.PaymentIntentID,
		Amount:          r.Amount,
		Reason:          r.Reason,
		Status:          string(r.Status),
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func NewRefundsResponse(rows []model.Refund) []RefundResponse {
	out := make([]RefundResponse, 0, len(rows))
	for i := range rows {
		out = append(out, NewRefundResponse(&rows[i]))
	}
	return out
}
