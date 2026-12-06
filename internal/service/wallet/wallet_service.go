package wallet

import (
	"context"
	"math"

	"dbobackend/internal/model"
	topuprepo "dbobackend/internal/repository/topup"
	transrepo "dbobackend/internal/repository/transaction"
	walletrepo "dbobackend/internal/repository/wallet"

	"dbobackend/internal/dto/auth"
	walletdto "dbobackend/internal/dto/wallet"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
}

type WalletService interface {
	GetWallet(ctx context.Context, userID uuid.UUID) (*model.Wallet, error)
	Topup(
		ctx context.Context,
		authCtx auth.AuthContext,
		input walletdto.WalletTopupRequest,
	) (*model.Topup, error)
	AdminSetStatusTopup(
		ctx context.Context,
		input walletdto.WalletSetTopupStatusRequest,
	) (*model.Topup, error)
	CreditMerchant(
		ctx context.Context,
		tx *gorm.DB,
		merchantID uuid.UUID,
		amount float64,
		txType model.TransactionType,
		ref model.ReferenceType,
		refID uuid.UUID,
	) error
	DebitMerchant(
		ctx context.Context,
		tx *gorm.DB,
		merchantID uuid.UUID,
		amount float64,
		ref model.ReferenceType,
		refID uuid.UUID,
	) error
}

type walletService struct {
	wallets walletrepo.WalletRepository
	topups  topuprepo.TopupRepository
	trans   transrepo.TransactionRepository
	tx      Transactor
}

func NewWalletService(
	wallets walletrepo.WalletRepository,
	topups topuprepo.TopupRepository,
	trans transrepo.TransactionRepository,
	tx Transactor,
) WalletService {
	return &walletService{
		wallets: wallets,
		topups:  topups,
		trans:   trans,
		tx:      tx,
	}
}

// DebitMerchant subtracts amount from the merchant's wallet and records a negative ledger entry.
// It must run inside the caller's transaction. Used by refund SUCCESS.
func (s *walletService) DebitMerchant(
	ctx context.Context,
	tx *gorm.DB,
	merchantID uuid.UUID,
	amount float64,
	ref model.ReferenceType,
	refID uuid.UUID,
) error {
	amount = roundMoney(amount)
	if amount <= 0 {
		return ErrInvalidAmount
	}

	// Lock wallet dulu, supaya cek saldo dan debit tidak bisa disela request lain.
	w, err := s.wallets.LockByUserID(ctx, tx, merchantID)
	if err != nil {
		return err
	}
	if w == nil {
		return ErrWalletNotFound
	}
	if roundMoney(w.Balance) < amount {
		return ErrInsufficientBalance
	}

	return s.creditWallet(ctx, tx, w.ID, -amount, model.TransactionRefund, ref, refID)
}

// creditWallet is the only place that changes a balance and writes its ledger row.
// amount positif untuk kredit, negatif untuk debit. Must run inside a transaction.
func (s *walletService) creditWallet(
	ctx context.Context,
	tx *gorm.DB,
	walletID uuid.UUID,
	amount float64,
	txType model.TransactionType,
	ref model.ReferenceType,
	refID uuid.UUID,
) error {
	if err := s.wallets.Credit(ctx, tx, walletID, amount); err != nil {
		return err
	}
	return s.trans.CreateTx(ctx, tx, &model.Transaction{
		WalletID:      walletID,
		Type:          txType,
		Amount:        amount,
		ReferenceType: ref,
		ReferenceID:   refID,
	})
}

// CreditMerchant adds amount to the wallet of merchantID and records the ledger entry.
// It must run inside the caller's transaction (passed as tx), so the balance change
// and the ledger row commit together with the caller's status update.
func (s *walletService) CreditMerchant(
	ctx context.Context,
	tx *gorm.DB,
	merchantID uuid.UUID,
	amount float64,
	txType model.TransactionType,
	ref model.ReferenceType,
	refID uuid.UUID,
) error {
	amount = roundMoney(amount)
	if amount <= 0 {
		return ErrInvalidAmount
	}

	w, err := s.wallets.FindByUserID(ctx, merchantID)
	if err != nil {
		return err
	}
	if w == nil {
		return ErrWalletNotFound
	}

	if err := s.wallets.Credit(ctx, tx, w.ID, amount); err != nil {
		return err
	}

	return s.trans.CreateTx(ctx, tx, &model.Transaction{
		WalletID:      w.ID,
		Type:          txType,
		Amount:        amount,
		ReferenceType: ref,
		ReferenceID:   refID,
	})
}

func (s *walletService) AdminSetStatusTopup(
	ctx context.Context,
	input walletdto.WalletSetTopupStatusRequest,
) (*model.Topup, error) {
	if model.TopupStatus(input.Status) != model.TopupSuccess &&
		model.TopupStatus(input.Status) != model.TopupFailed {
		return nil, ErrInvalidTopupStatus
	}

	var result *model.Topup
	err := s.tx.WithinTx(ctx, func(ctx context.Context, tx *gorm.DB) error {
		topupID, _ := uuid.Parse(input.TopupID)
		t, err := s.topups.LockByID(ctx, tx, topupID)
		if err != nil {
			return err
		}

		if t == nil {
			return ErrTopupNotFound
		}

		if t.Status != model.TopupPending {
			return ErrWalletTopupIsNotPending
		}

		updated, err := s.topups.UpdateStatus(ctx, tx, topupID, model.TopupStatus(input.Status))
		if err != nil {
			return err
		}

		if input.Status == string(model.TopupSuccess) {
			trx := &model.Transaction{
				WalletID:      updated.WalletID,
				Type:          model.TransactionTopup,
				Amount:        updated.Amount,
				ReferenceType: model.TransactionReferenceTopup,
				ReferenceID:   updated.ID,
			}

			if err := s.trans.CreateTx(ctx, tx, trx); err != nil {
				return err
			}

			if err := s.wallets.Credit(ctx, tx, updated.WalletID, updated.Amount); err != nil {
				return nil
			}
		}

		result = t
		result.Status = model.TopupStatus(input.Status)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *walletService) Topup(
	ctx context.Context,
	authCtx auth.AuthContext,
	input walletdto.WalletTopupRequest,
) (*model.Topup, error) {
	w, err := s.GetWallet(ctx, authCtx.User.ID)
	if err != nil {
		return nil, err
	}

	t, err := s.topups.Topup(ctx, w.ID, input.Amount)
	if err != nil {
		return nil, err
	}

	return t, nil
}

func (s *walletService) GetWallet(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	w, err := s.wallets.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, ErrWalletNotFound
	}
	return w, nil
}

func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}
