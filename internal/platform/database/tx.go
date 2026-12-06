package database

import (
	"context"

	"gorm.io/gorm"
)

// TxManager runs a function inside one DB transaction.
type TxManager struct {
	db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager {
	return &TxManager{db: db}
}

// WithinTx commits if fn returns nil and rolls back if it returns an error.
// fn receives the tx and must use it for every query that belongs to this transaction.
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(ctx, tx)
	})
}
