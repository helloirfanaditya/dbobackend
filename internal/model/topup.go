package model

import (
	"time"

	"github.com/google/uuid"
)

type TopupStatus string

const (
	TopupPending TopupStatus = "PENDING"
	TopupSuccess TopupStatus = "SUCCESS"
	TopupFailed  TopupStatus = "FAILED"
)

// Topup maps to the topups table.
type Topup struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	WalletID  uuid.UUID   `gorm:"type:uuid;not null;index" json:"walletId"`
	Amount    float64     `gorm:"type:numeric(15,2);not null" json:"amount"`
	Status    TopupStatus `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"`
	CreatedAt time.Time   `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time   `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updatedAt"`
}

func (Topup) TableName() string {
	return "topups"
}
