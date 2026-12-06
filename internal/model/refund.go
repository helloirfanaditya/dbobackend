package model

import (
	"time"

	"github.com/google/uuid"
)

type RefundStatus string

const (
	RefundRequested RefundStatus = "REQUESTED"
	RefundApproved  RefundStatus = "APPROVED"
	RefundRejected  RefundStatus = "REJECTED"
	RefundSuccess   RefundStatus = "SUCCESS"
	RefundFailed    RefundStatus = "FAILED"
)

// Refund maps to the refunds table.
// MerchantID is copied from the invoice when the refund is created, never from the client.
type Refund struct {
	ID              uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PaymentIntentID uuid.UUID    `gorm:"type:uuid;not null;index" json:"paymentIntentId"`
	MerchantID      uuid.UUID    `gorm:"type:uuid;not null;index" json:"merchantId"`
	Amount          float64      `gorm:"type:numeric(15,2);not null" json:"amount"`
	Reason          string       `gorm:"type:varchar(255)" json:"reason"`
	Status          RefundStatus `gorm:"type:varchar(20);not null;default:'REQUESTED'" json:"status"`
	CreatedAt       time.Time    `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
	UpdatedAt       time.Time    `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updatedAt"`
}

func (Refund) TableName() string {
	return "refunds"
}
