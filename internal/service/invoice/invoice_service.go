package invoice

import (
	"context"
	"crypto/rand"
	"dbobackend/internal/dto/auth"
	invoicedto "dbobackend/internal/dto/invoice"
	"dbobackend/internal/model"
	"dbobackend/internal/platform/validation"
	invoicerepo "dbobackend/internal/repository/invoice"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gookit/slog"
)

type InvoiceService interface {
	CreateInvoice(
		ctx context.Context,
		authCtx auth.AuthContext,
		input invoicedto.InvoiceCreateRequest,
	) error
	List(
		ctx context.Context,
		merchantID uuid.UUID,
		filter invoicedto.InvoiceListQuery,
	) ([]model.Invoice, int64, error)
	Update(
		ctx context.Context,
		ID, merchantID uuid.UUID,
		input invoicedto.UpdateInvoiceRequest,
	) error
	Detail(
		ctx context.Context,
		ID, merchantID uuid.UUID,
	) (*model.Invoice, error)
}

type invoiceService struct {
	invoice invoicerepo.InvoiceRepository
	now     func() time.Time
	log     *slog.Logger
}

func NewInvoiceService(invoice invoicerepo.InvoiceRepository, log *slog.Logger) InvoiceService {
	return &invoiceService{invoice: invoice, now: time.Now, log: log}
}

func (s *invoiceService) Detail(
	ctx context.Context,
	ID, merchantID uuid.UUID,
) (*model.Invoice, error) {
	r, err := s.invoice.FindByID(ctx, ID, merchantID)
	if err != nil {
		return nil, err
	}

	if r == nil {
		return nil, ErrInvoiceNotFound
	}

	return r, nil
}

func (s *invoiceService) Update(
	ctx context.Context,
	ID, merchantID uuid.UUID,
	input invoicedto.UpdateInvoiceRequest,
) error {
	r, err := s.invoice.FindByID(ctx, ID, merchantID)
	if err != nil {
		return err
	}

	if r == nil {
		return ErrInvoiceNotFound
	}

	if r.Status != model.InvoicePending {
		return ErrStatusIsNotPending
	}

	return s.invoice.Update(ctx, ID, merchantID, input)
}

func (s *invoiceService) List(
	ctx context.Context,
	merchantID uuid.UUID,
	filter invoicedto.InvoiceListQuery,
) ([]model.Invoice, int64, error) {
	rows, total, err := s.invoice.ListByMerchant(ctx, merchantID, filter)
	if err != nil {
		return nil, 0, err
	}

	return rows, total, nil
}

func (s *invoiceService) CreateInvoice(
	ctx context.Context,
	authCtx auth.AuthContext,
	input invoicedto.InvoiceCreateRequest,
) error {
	dueDate, _ := time.Parse("2006-01-02", input.DueDate)

	today := s.todayUTC(s.now())

	v := validation.New().
		AddIf(dueDate.Before(today), "dueDate", "INVOICE_DUE_DATE_IN_PAST", nil)

	if err := v.Err("Validation failed"); err != nil {
		return err
	}

	invoiceNumber, err := s.newInvoiceNumber(today)
	if err != nil {
		return err
	}
	paymentToken, err := s.newPaymentToken()
	if err != nil {
		return err
	}

	im := &model.Invoice{
		MerchantID:    authCtx.User.ID,
		InvoiceNumber: invoiceNumber,
		Description:   input.Description,
		Amount:        input.Amount,
		Status:        model.InvoicePending,
		DueDate:       dueDate,
		PaymentToken:  paymentToken,
	}

	if err := s.invoice.Create(ctx, im); err != nil {
		return err
	}

	s.log.WithData(slog.M{
		"event":       "invoice.created",
		"invoice_id":  im.ID,
		"merchant_id": im.MerchantID,
		"amount":      input.Amount,
	}).Info("invoice created")

	return nil
}

func (s *invoiceService) newPaymentToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *invoiceService) newInvoiceNumber(now time.Time) (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%s-%s", now.UTC().Format("20060102"), hex.EncodeToString(b)), nil
}

func (s *invoiceService) todayUTC(now time.Time) time.Time {
	y, m, d := now.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
