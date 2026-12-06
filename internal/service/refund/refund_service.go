package refund

import (
	"context"
	"math"

	"dbobackend/internal/model"
	invoicerepo "dbobackend/internal/repository/invoice"
	paymentrepo "dbobackend/internal/repository/payment"
	refundrepo "dbobackend/internal/repository/refund"

	"github.com/google/uuid"
	"github.com/gookit/slog"
	"gorm.io/gorm"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
}

// WalletDebitor is implemented by service/wallet. It locks the merchant's wallet,
// rejects if the balance is too low, and writes the REFUND ledger entry.
type WalletDebitor interface {
	DebitMerchant(
		ctx context.Context,
		tx *gorm.DB,
		merchantID uuid.UUID,
		amount float64,
		ref model.ReferenceType,
		refID uuid.UUID,
	) error
}

type RequestRefundInput struct {
	MerchantID uuid.UUID
	InvoiceID  uuid.UUID
	Reason     string
}

type RefundService interface {
	RequestRefund(ctx context.Context, in RequestRefundInput) (*model.Refund, error)
	ApproveRefund(ctx context.Context, id uuid.UUID) (*model.Refund, error)
	RejectRefund(ctx context.Context, id uuid.UUID) (*model.Refund, error)
	ProcessRefund(ctx context.Context, id uuid.UUID, status model.RefundStatus) (*model.Refund, error)
	ListRefunds(ctx context.Context, merchantID uuid.UUID, page, perPage int) ([]model.Refund, int64, error)
}

type refundService struct {
	refunds  refundrepo.RefundRepository
	intents  paymentrepo.PaymentRepository
	invoices invoicerepo.InvoiceRepository
	wallets  WalletDebitor
	tx       Transactor
	log      *slog.Logger
}

func NewRefundService(
	refunds refundrepo.RefundRepository,
	intents paymentrepo.PaymentRepository,
	invoices invoicerepo.InvoiceRepository,
	wallets WalletDebitor,
	tx Transactor,
	log *slog.Logger,
) RefundService {
	return &refundService{
		refunds:  refunds,
		intents:  intents,
		invoices: invoices,
		wallets:  wallets,
		tx:       tx,
		log:      log,
	}
}

func (s *refundService) RequestRefund(ctx context.Context, in RequestRefundInput) (*model.Refund, error) {
	inv, err := s.invoices.FindByID(ctx, in.InvoiceID, in.MerchantID)
	if err != nil {
		return nil, err
	}
	if inv == nil {
		return nil, ErrInvoiceNotFound
	}

	intent, err := s.intents.FindSuccessByInvoice(ctx, inv.ID)
	if err != nil {
		return nil, err
	}
	if intent == nil {
		return nil, ErrIntentNotRefundable
	}

	rf := &model.Refund{
		PaymentIntentID: intent.ID,
		MerchantID:      in.MerchantID,
		Amount:          intent.Amount,
		Reason:          in.Reason,
		Status:          model.RefundRequested,
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context, tx *gorm.DB) error {
		locked, err := s.intents.LockByID(ctx, tx, intent.ID)
		if err != nil {
			return err
		}
		if locked == nil {
			return ErrIntentNotFound
		}

		exists, err := s.refunds.ExistsActiveByPaymentIntent(ctx, tx, intent.ID)
		if err != nil {
			return err
		}
		if exists {
			return ErrRefundAlreadyExists
		}

		return s.refunds.Create(ctx, tx, rf)
	})
	if err != nil {
		return nil, err
	}

	s.log.WithData(slog.M{
		"event":       "refund.requested",
		"invoice_id":  inv.ID,
		"merchant_id": in.MerchantID,
		"amount":      intent.Amount,
	}).Info("refund requested")

	return rf, nil
}

// ApproveRefund moves REQUESTED → APPROVED.
func (s *refundService) ApproveRefund(ctx context.Context, id uuid.UUID) (*model.Refund, error) {
	r, err := s.transition(ctx, id, model.RefundRequested, model.RefundApproved)
	if err != nil {
		return nil, err
	}

	s.log.WithData(slog.M{
		"event":       "refund.approve",
		"merchant_id": r.MerchantID,
		"amount":      r.Amount,
	}).Info("refund approve")

	return r, nil
}

func (s *refundService) RejectRefund(ctx context.Context, id uuid.UUID) (*model.Refund, error) {
	return s.transition(ctx, id, model.RefundRequested, model.RefundRejected)
}

func (s *refundService) ProcessRefund(ctx context.Context, id uuid.UUID, status model.RefundStatus) (*model.Refund, error) {
	if status != model.RefundSuccess && status != model.RefundFailed {
		return nil, ErrInvalidRefundStatus
	}

	var result *model.Refund
	err := s.tx.WithinTx(ctx, func(ctx context.Context, tx *gorm.DB) error {
		// Lock order: refund dulu, lalu wallet (di dalam DebitMerchant).
		rf, err := s.refunds.LockByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if rf == nil {
			return ErrRefundNotFound
		}
		if rf.Status != model.RefundApproved {
			return ErrRefundInvalidState
		}

		if status == model.RefundSuccess {
			if err := s.wallets.DebitMerchant(
				ctx, tx,
				rf.MerchantID,
				rf.Amount,
				model.TransactionReferenceRefund,
				rf.ID,
			); err != nil {
				return err
			}
		}

		if err := s.refunds.UpdateStatus(ctx, tx, rf.ID, status); err != nil {
			return err
		}
		rf.Status = status
		result = rf
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *refundService) ListRefunds(ctx context.Context, merchantID uuid.UUID, page, perPage int) ([]model.Refund, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	return s.refunds.ListByMerchant(ctx, merchantID, page, perPage)
}

// transition changes status only if the current status is `from`. Used by approve and reject.
func (s *refundService) transition(
	ctx context.Context,
	id uuid.UUID,
	from, to model.RefundStatus,
) (*model.Refund, error) {
	var result *model.Refund
	err := s.tx.WithinTx(ctx, func(ctx context.Context, tx *gorm.DB) error {
		rf, err := s.refunds.LockByID(ctx, tx, id)
		if err != nil {
			return err
		}
		if rf == nil {
			return ErrRefundNotFound
		}
		if rf.Status != from {
			return ErrRefundInvalidState
		}
		if err := s.refunds.UpdateStatus(ctx, tx, rf.ID, to); err != nil {
			return err
		}
		rf.Status = to
		result = rf
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// roundMoney rounds to 2 decimals, since amounts are float64 and NUMERIC(15,2) in the DB.
func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
