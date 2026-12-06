package model

import (
	"time"

	"github.com/google/uuid"
)

type InvoiceStatus string

const (
	InvoicePending InvoiceStatus = "PENDING"
	InvoicePaid    InvoiceStatus = "PAID"
	InvoiceExpired InvoiceStatus = "EXPIRED"
)

// Invoice maps to the invoices table.
type Invoice struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID    uuid.UUID     `gorm:"type:uuid;not null;index" json:"merchantId"`
	InvoiceNumber string        `gorm:"type:varchar(50);not null;uniqueIndex" json:"invoiceNumber"`
	Description   string        `gorm:"type:varchar(255)" json:"description"`
	Amount        float64       `gorm:"type:numeric(15,2);not null" json:"amount"`
	Status        InvoiceStatus `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"`
	DueDate       time.Time     `gorm:"type:date;not null" json:"dueDate"`
	PaymentToken  string        `gorm:"type:varchar(64);not null;uniqueIndex" json:"paymentToken"`
	CreatedAt     time.Time     `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
	UpdatedAt     time.Time     `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updatedAt"`
}

func (Invoice) TableName() string {
	return "invoices"
}
