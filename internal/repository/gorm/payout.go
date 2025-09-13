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

func (r *gormPayoutRepository) Save(ctx context.Context, payout *domain.Payout) error {
	return r.db.WithContext(ctx).Create(payout).Error
}
