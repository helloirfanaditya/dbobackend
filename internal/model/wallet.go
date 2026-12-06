package model

import (
	"time"

	"github.com/google/uuid"
)

// Wallet maps to the wallets table. One wallet per merchant (user).
type Wallet struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"userId"`
	Balance   float64   `gorm:"type:numeric(15,2);not null;default:0" json:"balance"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;autoUpdateTime" json:"updatedAt"`
}

func (Wallet) TableName() string {
	return "wallets"
}
