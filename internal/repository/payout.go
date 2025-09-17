package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"
)

type PayoutRepository interface {
	Save(ctx context.Context, payout *domain.Payout) error
	Update(ctx context.Context, payout *domain.Payout) error
	FindByID(ctx context.Context, id string) (*domain.Payout, error)
	FindByCreatorID(ctx context.Context, creatorID string) ([]domain.Payout, error)
	FindAllPending(ctx context.Context) ([]domain.Payout, error)
}
