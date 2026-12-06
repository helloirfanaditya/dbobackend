package topup

import (
	"context"
	"dbobackend/internal/model"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TopupRepository interface {
	Topup(ctx context.Context, walletID uuid.UUID, amount float64) (*model.Topup, error)
	UpdateStatus(
		ctx context.Context,
		tx *gorm.DB,
		id uuid.UUID,
		status model.TopupStatus,
	) (*model.Topup, error)
	GetTopupByID(ctx context.Context, ID uuid.UUID) (*model.Topup, error)
	LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Topup, error)
}

type topupRepository struct {
	db *gorm.DB
}

func NewTopupRepository(db *gorm.DB) TopupRepository {
	return &topupRepository{db: db}
}

func (r *topupRepository) UpdateStatus(
	ctx context.Context,
	tx *gorm.DB,
	ID uuid.UUID,
	status model.TopupStatus,
) (*model.Topup, error) {
	res := tx.WithContext(ctx).
		Model(&model.Topup{}).
		Where("id = ?", ID).
		Update("status", status)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var t *model.Topup

	if err := tx.WithContext(ctx).Where("id = ?", ID).First(&t).Error; err != nil {
		return nil, err
	}

	return t, nil
}

func (r *topupRepository) LockByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.Topup, error) {
	var t model.Topup
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&t, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *topupRepository) GetTopupByID(ctx context.Context, ID uuid.UUID) (*model.Topup, error) {
	var t *model.Topup
	if err := r.db.WithContext(ctx).Where("id = ?", ID).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return t, nil
}

func (r *topupRepository) Topup(ctx context.Context, walletID uuid.UUID, amount float64) (*model.Topup, error) {

	t := &model.Topup{
		WalletID: walletID,
		Amount:   amount,
		Status:   model.TopupPending,
	}

	if err := r.db.WithContext(ctx).Create(t).Error; err != nil {
		return nil, err
	}

	return t, nil

}
