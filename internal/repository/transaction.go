package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"
)

type TransactionRepository interface {
	Save(ctx context.Context, transaction *domain.Transaction) error
	FindByID(ctx context.Context, id string) (*domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	FindByCreatorID(ctx context.Context, creatorID string) ([]domain.Transaction, error) // <-- TAMBAHKAN INI
}
