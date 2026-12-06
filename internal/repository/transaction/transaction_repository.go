package transaction

import (
	"context"
	"dbobackend/internal/model"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	CreateTx(ctx context.Context, tx *gorm.DB, trx *model.Transaction) error
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) CreateTx(ctx context.Context, tx *gorm.DB, trx *model.Transaction) error {
	return tx.WithContext(ctx).Create(&trx).Error
}
