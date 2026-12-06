package refund

import (
	"context"
	"errors"

	"dbobackend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RefundRepository interface {
	// Create is called outside a transaction. The refund starts as REQUESTED.
	Create(ctx context.Context, tx *gorm.DB, rf *model.Refund) error
	// FindByIDAndMerchant returns (nil, nil) when not found or owned by another merchant.
	FindByIDAndMerchant(ctx context.Context, id, merchantID uuid.UUID) (*model.Refund, error)
	ListByMerchant(ctx context.Context, merchantID uuid.UUID, page, perPage int) ([]model.Refund, int64, error)
	// LockByID must be called inside a transaction. Runs SELECT ... FOR UPDATE.
	LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Refund, error)
	// SumActiveByPaymentIntent returns the total of refunds that still count against
	// the intent (everything except FAILED and REJECTED). Must be called inside a transaction.
	SumActiveByPaymentIntent(ctx context.Context, tx *gorm.DB, intentID uuid.UUID) (float64, error)
	// UpdateStatus must be called inside a transaction.
	UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status model.RefundStatus) error
	ExistsActiveByPaymentIntent(ctx context.Context, tx *gorm.DB, intentID uuid.UUID) (bool, error)
}

type refundRepository struct {
	db *gorm.DB
}

func NewRefundRepository(db *gorm.DB) RefundRepository {
	return &refundRepository{db: db}
}

func (r *refundRepository) ExistsActiveByPaymentIntent(ctx context.Context, tx *gorm.DB, intentID uuid.UUID) (bool, error) {
	var count int64
	err := tx.WithContext(ctx).
		Model(&model.Refund{}).
		Where("payment_intent_id = ? AND status NOT IN ?", intentID,
			[]model.RefundStatus{model.RefundFailed, model.RefundRejected}).
		Count(&count).Error
	return count > 0, err
}

func (r *refundRepository) Create(ctx context.Context, tx *gorm.DB, rf *model.Refund) error {
	return tx.WithContext(ctx).Create(rf).Error
}

func (r *refundRepository) FindByIDAndMerchant(ctx context.Context, id, merchantID uuid.UUID) (*model.Refund, error) {
	var rf model.Refund
	err := r.db.WithContext(ctx).
		Where("id = ? AND merchant_id = ?", id, merchantID).
		First(&rf).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rf, nil
}

func (r *refundRepository) ListByMerchant(ctx context.Context, merchantID uuid.UUID, page, perPage int) ([]model.Refund, int64, error) {
	db := r.db.WithContext(ctx).Model(&model.Refund{}).Where("merchant_id = ?", merchantID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []model.Refund
	err := db.Order("created_at DESC").
		Limit(perPage).
		Offset((page - 1) * perPage).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *refundRepository) LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Refund, error) {
	var rf model.Refund
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&rf, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rf, nil
}

func (r *refundRepository) SumActiveByPaymentIntent(ctx context.Context, tx *gorm.DB, intentID uuid.UUID) (float64, error) {
	var total float64
	err := tx.WithContext(ctx).
		Model(&model.Refund{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("payment_intent_id = ? AND status NOT IN ?", intentID,
			[]model.RefundStatus{model.RefundFailed, model.RefundRejected}).
		Scan(&total).Error
	return total, err
}

func (r *refundRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status model.RefundStatus) error {
	res := tx.WithContext(ctx).
		Model(&model.Refund{}).
		Where("id = ?", id).
		Update("status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
