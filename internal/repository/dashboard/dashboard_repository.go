package dashboard

import (
	"context"
	"time"

	"dbobackend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DashboardFilter is the repository-level filter. From is inclusive, To is exclusive.
type DashboardFilter struct {
	MerchantID *uuid.UUID
	From       *time.Time
	To         *time.Time
}

type InvoiceStatusCount struct {
	Status string
	Count  int64
}

type PaymentStatusSummary struct {
	Status string
	Count  int64
	Total  float64
}

type DashboardStats struct {
	InvoicesByStatus    []InvoiceStatusCount
	PaymentsByStatus    []PaymentStatusSummary
	RefundsSuccessTotal float64
}

type DashboardRepository interface {
	Stats(ctx context.Context, f DashboardFilter) (*DashboardStats, error)
}

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) DashboardRepository {
	return &dashboardRepository{db: db}
}

// Stats runs three aggregate queries, one per table. No N+1.
func (r *dashboardRepository) Stats(ctx context.Context, f DashboardFilter) (*DashboardStats, error) {
	db := r.db.WithContext(ctx)
	out := &DashboardStats{}

	inv := db.Model(&model.Invoice{}).
		Select("invoices.status AS status, COUNT(*) AS count").
		Group("invoices.status")
	if err := applyInvoiceFilter(inv, f).Scan(&out.InvoicesByStatus).Error; err != nil {
		return nil, err
	}

	pay := db.Model(&model.PaymentIntent{}).
		Joins("JOIN invoices ON invoices.id = payment_intents.invoice_id").
		Select("payment_intents.status AS status, COUNT(*) AS count, COALESCE(SUM(payment_intents.amount), 0) AS total").
		Group("payment_intents.status")
	if err := applyPaymentFilter(pay, f).Scan(&out.PaymentsByStatus).Error; err != nil {
		return nil, err
	}

	ref := db.Model(&model.Refund{}).
		Select("COALESCE(SUM(refunds.amount), 0)").
		Where("refunds.status = ?", model.RefundSuccess)
	if err := applyRefundFilter(ref, f).Scan(&out.RefundsSuccessTotal).Error; err != nil {
		return nil, err
	}

	return out, nil
}

func applyInvoiceFilter(q *gorm.DB, f DashboardFilter) *gorm.DB {
	if f.MerchantID != nil {
		q = q.Where("invoices.merchant_id = ?", *f.MerchantID)
	}
	return applyDate(q, "invoices.created_at", f)
}

func applyPaymentFilter(q *gorm.DB, f DashboardFilter) *gorm.DB {
	if f.MerchantID != nil {
		q = q.Where("invoices.merchant_id = ?", *f.MerchantID)
	}
	return applyDate(q, "payment_intents.created_at", f)
}

func applyRefundFilter(q *gorm.DB, f DashboardFilter) *gorm.DB {
	if f.MerchantID != nil {
		q = q.Where("refunds.merchant_id = ?", *f.MerchantID)
	}
	return applyDate(q, "refunds.created_at", f)
}

func applyDate(q *gorm.DB, column string, f DashboardFilter) *gorm.DB {
	if f.From != nil {
		q = q.Where(column+" >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where(column+" < ?", *f.To)
	}
	return q
}
