package model

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TransactionTopup   TransactionType = "TOPUP"
	TransactionPayment TransactionType = "PAYMENT"
	TransactionRefund  TransactionType = "REFUND"
)

type ReferenceType string

const (
	TransactionReferenceTopup         ReferenceType = "TOPUP"
	TransactionReferencePaymentIntent ReferenceType = "PAYMENT_INTENT"
	TransactionReferenceRefund        ReferenceType = "REFUND"
)

// Transaction maps to the transactions ledger.
// Amount is signed: positive adds to the balance, negative subtracts.
// SUM(amount) per wallet should always equal wallets.balance.
type Transaction struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	WalletID      uuid.UUID       `gorm:"type:uuid;not null;index" json:"walletId"`
	Type          TransactionType `gorm:"type:varchar(20);not null" json:"type"`
	Amount        float64         `gorm:"type:numeric(15,2);not null" json:"amount"`
	ReferenceType ReferenceType   `gorm:"type:varchar(20);not null" json:"referenceType"`
	ReferenceID   uuid.UUID       `gorm:"type:uuid;not null" json:"referenceId"`
	CreatedAt     time.Time       `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
}

func (Transaction) TableName() string {
	return "transactions"
}
