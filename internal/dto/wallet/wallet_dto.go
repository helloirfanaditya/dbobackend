package wallet

import (
	"time"

	"dbobackend/internal/model"

	"github.com/google/uuid"
)

type WalletTopupRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type WalletSetTopupStatusRequest struct {
	TopupID string `json:"topupId" binding:"required,uuid"`
	Status  string `json:"status" binding:"required"`
}

type WalletListTransactionsQuery struct {
	Page    int `form:"page,default=1" binding:"min=1"`
	PerPage int `form:"perPage,default=10" binding:"min=1,max=100"`
}

// ---------- Responses ----------

type WalletResponse struct {
	ID        uuid.UUID `json:"id"`
	Balance   float64   `json:"balance"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type WalletTopupResponse struct {
	ID        uuid.UUID `json:"id"`
	WalletID  uuid.UUID `json:"walletId"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type WalletTransactionResponse struct {
	ID            uuid.UUID `json:"id"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	ReferenceType string    `json:"referenceType"`
	ReferenceID   uuid.UUID `json:"referenceId"`
	CreatedAt     time.Time `json:"createdAt"`
}

func NewWalletResponse(w *model.Wallet) WalletResponse {
	return WalletResponse{
		ID:        w.ID,
		Balance:   w.Balance,
		UpdatedAt: w.UpdatedAt,
	}
}

func NewWalletTopupResponse(t *model.Topup) WalletTopupResponse {
	return WalletTopupResponse{
		ID:        t.ID,
		WalletID:  t.WalletID,
		Amount:    t.Amount,
		Status:    string(t.Status),
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

func NewWalletTransactionResponse(t *model.Transaction) WalletTransactionResponse {
	return WalletTransactionResponse{
		ID:            t.ID,
		Type:          string(t.Type),
		Amount:        t.Amount,
		ReferenceType: string(t.ReferenceType),
		ReferenceID:   t.ReferenceID,
		CreatedAt:     t.CreatedAt,
	}
}
