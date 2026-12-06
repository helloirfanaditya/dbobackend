package payment

import (
	"context"
	"errors"
	"time"

	"dbobackend/internal/model"
	invoicerepo "dbobackend/internal/repository/invoice"
	paymentrepo "dbobackend/internal/repository/payment"

	"github.com/google/uuid"
	"github.com/gookit/slog"
	"gorm.io/gorm"
)

// Transactor runs fn inside one DB transaction and passes the tx to fn.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
}

// WalletCreditor is implemented by service/wallet. It keeps the balance and
// ledger logic in one place, so payment never touches wallet tables directly.
type WalletCreditor interface {
	CreditMerchant(
		ctx context.Context,
		tx *gorm.DB,
		merchantID uuid.UUID,
		amount float64,
		txType model.TransactionType,
		ref model.ReferenceType,
		refID uuid.UUID,
	) error
}

type PaymentService interface {
	GetInvoiceByToken(ctx context.Context, token string) (*model.Invoice, error)
	CreateIntent(ctx context.Context, token string, method model.PaymentMethod) (*model.PaymentIntent, error)
	SetIntentStatus(ctx context.Context, intentID uuid.UUID, status model.PaymentIntentStatus) (*model.PaymentIntent, error)
}

type paymentService struct {
	invoices invoicerepo.InvoiceRepository
	intents  paymentrepo.PaymentRepository
	wallets  WalletCreditor
	tx       Transactor
	now      func() time.Time
	log      *slog.Logger
}

func NewPaymentService(
	invoices invoicerepo.InvoiceRepository,
	intents paymentrepo.PaymentRepository,
	wallets WalletCreditor,
	tx Transactor,
	log *slog.Logger,
) PaymentService {
	return &paymentService{
		invoices: invoices,
		intents:  intents,
		wallets:  wallets,
		tx:       tx,
		now:      time.Now,
		log:      log,
	}
}

// GetInvoiceByToken is the public lookup behind /pay/:token.
func (s *paymentService) GetInvoiceByToken(ctx context.Context, token string) (*model.Invoice, error) {
	inv, err := s.invoices.FindByPaymentToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, ErrInvoiceNotFound
	}
	return inv, nil
}

// CreateIntent records the payer's chosen method as a PENDING intent.
// Nothing else changes: no balance, no ledger, no invoice status.
func (s *paymentService) CreateIntent(
	ctx context.Context,
	token string,
	method model.PaymentMethod,
) (*model.PaymentIntent, error) {
	inv, err := s.GetInvoiceByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if inv.Status != model.InvoicePending {
		return nil, ErrInvoiceNotPayable
	}

	// Due date is checked here, not only by status, because EXPIRED is set lazily.
	if inv.DueDate.Before(todayUTC(s.now())) {
		return nil, ErrInvoiceExpired
	}

	intent := &model.PaymentIntent{
		InvoiceID:     inv.ID,
		PaymentMethod: method,
		Amount:        inv.Amount, // dari invoice, bukan dari client
		Status:        model.PaymentIntentPending,
	}
	if err := s.intents.Create(ctx, intent); err != nil {
		return nil, err
	}

	s.log.WithData(slog.M{
		"event":      "payment_intent.created",
		"invoice_id": inv.ID,
		"amount":     intent.Amount,
	}).Info("payment intent created")

	return intent, nil
}

// SetIntentStatus is the admin action. SUCCESS commits the intent, the invoice,
// the merchant balance, and the ledger together, or none of them.
func (s *paymentService) SetIntentStatus(
	ctx context.Context,
	intentID uuid.UUID,
	status model.PaymentIntentStatus,
) (*model.PaymentIntent, error) {
	if status != model.PaymentIntentSuccess && status != model.PaymentIntentFailed {
		return nil, ErrInvalidIntentStatus
	}

	var result *model.PaymentIntent
	err := s.tx.WithinTx(ctx, func(ctx context.Context, tx *gorm.DB) error {
		// Lock intent. Request kedua untuk intent yang sama menunggu di sini.
		intent, err := s.intents.LockByID(ctx, tx, intentID)
		if err != nil {
			return err
		}
		if intent == nil {
			return ErrIntentNotFound
		}
		if intent.Status != model.PaymentIntentPending {
			return ErrIntentNotPending
		}

		if status == model.PaymentIntentFailed {
			if err := s.intents.UpdateStatus(ctx, tx, intent.ID, status); err != nil {
				return err
			}
			intent.Status = status
			result = intent
			return nil
		}

		inv, err := s.invoices.MarkPaid(ctx, tx, intent.InvoiceID)
		if errors.Is(err, invoicerepo.ErrNotPayable) {
			return ErrInvoiceNotPayable
		}
		if err != nil {
			return err
		}

		if err := s.intents.UpdateStatus(ctx, tx, intent.ID, status); err != nil {
			return err
		}
		if err := s.wallets.CreditMerchant(
			ctx, tx,
			inv.MerchantID,
			intent.Amount,
			model.TransactionPayment,
			model.TransactionReferencePaymentIntent,
			intent.ID,
		); err != nil {
			return err
		}

		intent.Status = status
		result = intent
		return nil
	})
	if err != nil {
		return nil, err
	}

	if status == model.PaymentIntentFailed {
		s.log.WithData(slog.M{
			"event":      "payment_intent.failed",
			"invoice_id": result.InvoiceID,
			"amount":     result.Amount,
		}).Info("payment intent failed")
	}
	if status == model.PaymentIntentSuccess {
		s.log.WithData(slog.M{
			"event":      "payment_intent.success",
			"invoice_id": result.InvoiceID,
			"amount":     result.Amount,
		}).Info("payment intent success")
	}
	return result, nil
}

// todayUTC returns today's date at 00:00 UTC, so only the calendar date is compared.
func todayUTC(now time.Time) time.Time {
	y, m, d := now.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
