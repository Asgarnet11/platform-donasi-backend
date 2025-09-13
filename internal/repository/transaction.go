package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"
)

type TransactionRepository interface {
	Save(ctx context.Context, transaction *domain.Transaction) error
	FindByID(ctx context.Context, id string) (*domain.Transaction, error) // <-- Tambahkan ini
	Update(ctx context.Context, transaction *domain.Transaction) error    // <-- Tambahkan ini
}
