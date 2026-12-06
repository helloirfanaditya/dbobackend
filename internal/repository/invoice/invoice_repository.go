package invoice

import (
	"context"
	invoicedto "dbobackend/internal/dto/invoice"
	"dbobackend/internal/model"
	"errors"
	"fmt"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrNotPayable = errors.New("invoice is not payable")

type InvoiceRepository interface {
	Create(ctx context.Context, t *model.Invoice) error
	ListByMerchant(
		ctx context.Context,
		merchantID uuid.UUID,
		filter invoicedto.InvoiceListQuery,
	) ([]model.Invoice, int64, error)
	FindByID(ctx context.Context, ID, merchantID uuid.UUID) (*model.Invoice, error)
	Update(
		ctx context.Context,
		ID, merchantID uuid.UUID,
		u invoicedto.UpdateInvoiceRequest,
	) error
	FindByPaymentToken(ctx context.Context, token string) (*model.Invoice, error)
	MarkPaid(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Invoice, error)
}

type invoiceRepository struct {
	db *gorm.DB
}

func NewInvoiceRepository(db *gorm.DB) InvoiceRepository {
	return &invoiceRepository{db}
}

func (r *invoiceRepository) MarkPaid(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Invoice, error) {
	res := tx.WithContext(ctx).
		Model(&model.Invoice{}).
		Where("id = ? AND status = ?", id, model.InvoicePending).
		Updates(map[string]any{
			"status":     model.InvoicePaid,
			"updated_at": gorm.Expr("NOW()"),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotPayable
	}

	var inv model.Invoice
	if err := tx.WithContext(ctx).First(&inv, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *invoiceRepository) Update(
	ctx context.Context,
	ID, merchantID uuid.UUID,
	u invoicedto.UpdateInvoiceRequest,
) error {
	values := map[string]any{"updated_at": gorm.Expr("NOW()")}
	if u.Description != nil {
		values["description"] = *u.Description
	}
	if u.DueDate != nil {
		values["due_date"] = *u.DueDate
	}

	if err := r.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("id = ? AND merchant_id = ? ", ID, merchantID).
		Updates(values).Error; err != nil {
		return err
	}

	log.Printf("values=%#v", values)

	return nil
}

func (r *invoiceRepository) FindByID(ctx context.Context, ID, merchantID uuid.UUID) (*model.Invoice, error) {
	var i *model.Invoice

	if err := r.db.WithContext(ctx).
		Where("id = ? AND merchant_id = ?", ID, merchantID).
		First(&i).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return i, nil
}

func (r *invoiceRepository) Create(ctx context.Context, t *model.Invoice) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *invoiceRepository) FindByPaymentToken(ctx context.Context, token string) (*model.Invoice, error) {
	var inv model.Invoice
	if err := r.db.WithContext(ctx).
		Where("payment_token = ?", token).
		First(&inv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &inv, nil
}

func (r *invoiceRepository) ListByMerchant(
	ctx context.Context,
	merchantID uuid.UUID,
	filter invoicedto.InvoiceListQuery,
) ([]model.Invoice, int64, error) {

	var (
		total int64
		rows  []model.Invoice
	)

	query := r.db.WithContext(ctx).Model(&model.Invoice{})
	query = query.Where("merchant_id = ?", merchantID)

	if filter.Search != nil && *filter.Search != "" {
		search := fmt.Sprintf("%%%s%%", *filter.Search)
		query = query.Where("invoice_number ILIKE ?", search)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit

	if err := query.Order("created_at DESC").
		Limit(filter.Limit).
		Offset(offset).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	return rows, total, nil

}
