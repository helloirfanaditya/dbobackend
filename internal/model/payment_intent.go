package model

import (
	"time"

	"github.com/google/uuid"
)

type PaymentMethod string

const (
	PaymentMethodWallet       PaymentMethod = "WALLET"
	PaymentMethodVADummy      PaymentMethod = "VA_DUMMY"
	PaymentMethodEWalletDummy PaymentMethod = "EWALLET_DUMMY"
)

type PaymentIntentStatus string

const (
	PaymentIntentPending PaymentIntentStatus = "PENDING"
	PaymentIntentSuccess PaymentIntentStatus = "SUCCESS"
	PaymentIntentFailed  PaymentIntentStatus = "FAILED"
)

// PaymentIntent maps to the payment_intents table.
// Amount is copied from the invoice when the intent is created, never taken from the client.
type PaymentIntent struct {
	ID            uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InvoiceID     uuid.UUID           `gorm:"type:uuid;not null;index" json:"invoiceId"`
	PaymentMethod PaymentMethod       `gorm:"type:varchar(20);not null" json:"paymentMethod"`
	Amount        float64             `gorm:"type:numeric(15,2);not null" json:"amount"`
	Status        PaymentIntentStatus `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"`
	CreatedAt     time.Time           `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time           `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updatedAt"`
}

func (PaymentIntent) TableName() string {
	return "payment_intents"
}
