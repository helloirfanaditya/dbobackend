package dashboard

import (
	"context"
	"time"

	"dbobackend/internal/platform/validation"
	dashboardrepo "dbobackend/internal/repository/dashboard"

	"github.com/google/uuid"
)

type DashboardInput struct {
	MerchantID *uuid.UUID
	From       *time.Time // inklusif
	To         *time.Time // inklusif
}

// DashboardResult always contains every status, even when its count is zero.
type DashboardResult struct {
	TotalInvoices      int64
	InvoicesByStatus   map[string]int64
	PaymentsByStatus   map[string]dashboardrepo.PaymentStatusSummary
	TotalPaymentAmount float64
	TotalRefundAmount  float64
}

type DashboardService interface {
	Dashboard(ctx context.Context, in DashboardInput) (*DashboardResult, error)
}

type dashboardService struct {
	repo dashboardrepo.DashboardRepository
}

func NewDashboardService(repo dashboardrepo.DashboardRepository) DashboardService {
	return &dashboardService{repo: repo}
}

func (s *dashboardService) Dashboard(ctx context.Context, in DashboardInput) (*DashboardResult, error) {
	if err := validation.New().
		AddIf(in.From != nil && in.To != nil && in.To.Before(*in.From), "to", "DASHBOARD_INVALID_DATE_RANGE", nil).
		Err("dashboard filter rejected"); err != nil {
		return nil, err
	}

	// Ubah To inklusif menjadi exklusif (awal hari berikutnya).
	f := dashboardrepo.DashboardFilter{MerchantID: in.MerchantID, From: in.From}
	if in.To != nil {
		exclusive := in.To.AddDate(0, 0, 1)
		f.To = &exclusive
	}

	stats, err := s.repo.Stats(ctx, f)
	if err != nil {
		return nil, err
	}

	res := &DashboardResult{
		InvoicesByStatus: map[string]int64{"PENDING": 0, "PAID": 0, "EXPIRED": 0},
		PaymentsByStatus: map[string]dashboardrepo.PaymentStatusSummary{
			"PENDING": {Status: "PENDING"},
			"SUCCESS": {Status: "SUCCESS"},
			"FAILED":  {Status: "FAILED"},
		},
		TotalRefundAmount: stats.RefundsSuccessTotal,
	}

	for _, row := range stats.InvoicesByStatus {
		res.InvoicesByStatus[row.Status] = row.Count
		res.TotalInvoices += row.Count
	}
	for _, row := range stats.PaymentsByStatus {
		res.PaymentsByStatus[row.Status] = row
	}
	res.TotalPaymentAmount = res.PaymentsByStatus["SUCCESS"].Total

	return res, nil
}
