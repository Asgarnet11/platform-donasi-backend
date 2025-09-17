package gorm

import (
	"context"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"

	"gorm.io/gorm"
)

type gormPayoutRepository struct {
	db *gorm.DB
}

func NewGormPayoutRepository(db *gorm.DB) repository.PayoutRepository {
	return &gormPayoutRepository{db: db}
}

func (r *gormPayoutRepository) FindByCreatorID(ctx context.Context, creatorID string) ([]domain.Payout, error) {
	var payouts []domain.Payout
	err := r.db.WithContext(ctx).Where("creator_id = ?", creatorID).Order("created_at desc").Find(&payouts).Error
	return payouts, err
}

func (r *gormPayoutRepository) Save(ctx context.Context, payout *domain.Payout) error {
	return r.db.WithContext(ctx).Create(payout).Error
}

// Tambahkan metode-metode di bawah ini
func (r *gormPayoutRepository) Update(ctx context.Context, payout *domain.Payout) error {
	return r.db.WithContext(ctx).Save(payout).Error
}

func (r *gormPayoutRepository) FindByID(ctx context.Context, id string) (*domain.Payout, error) {
	var payout domain.Payout
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&payout).Error; err != nil {
		return nil, err
	}
	return &payout, nil
}

func (r *gormPayoutRepository) FindAllPending(ctx context.Context) ([]domain.Payout, error) {
	var payouts []domain.Payout
	err := r.db.WithContext(ctx).Where("status = ?", "pending").Order("created_at asc").Find(&payouts).Error
	return payouts, err
}
