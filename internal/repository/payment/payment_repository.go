package payment

import (
	"context"
	"errors"

	"dbobackend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentRepository interface {
	// Create is called outside a transaction. The intent starts as PENDING.
	Create(ctx context.Context, p *model.PaymentIntent) error
	// LockByID must be called inside a transaction. Runs SELECT ... FOR UPDATE.
	// Returns (nil, nil) when the intent doesn't exist.
	LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.PaymentIntent, error)
	// UpdateStatus must be called inside a transaction.
	UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status model.PaymentIntentStatus) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.PaymentIntent, error)
	FindSuccessByInvoice(ctx context.Context, invoiceID uuid.UUID) (*model.PaymentIntent, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) FindSuccessByInvoice(ctx context.Context, invoiceID uuid.UUID) (*model.PaymentIntent, error) {
	var p model.PaymentIntent
	err := r.db.WithContext(ctx).
		Where("invoice_id = ? AND status = ?", invoiceID, model.PaymentIntentSuccess).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.PaymentIntent, error) {
	var p model.PaymentIntent
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) Create(ctx context.Context, p *model.PaymentIntent) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *paymentRepository) LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.PaymentIntent, error) {
	var p model.PaymentIntent
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status model.PaymentIntentStatus) error {
	res := tx.WithContext(ctx).
		Model(&model.PaymentIntent{}).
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
