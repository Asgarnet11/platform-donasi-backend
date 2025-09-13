package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"
)

type PayoutRepository interface {
	Save(ctx context.Context, payout *domain.Payout) error
}
