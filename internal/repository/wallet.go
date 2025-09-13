package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"

	"gorm.io/gorm"
)

type WalletRepository interface {
	FindByUserID(ctx context.Context, userID string) (*domain.Wallet, error)
	Create(ctx context.Context, wallet *domain.Wallet) error
	// Menggunakan transaction agar operasi ke ledger dan wallet aman
	CreateLedgerAndAndUpdateWallet(ctx context.Context, tx *gorm.DB, entry *domain.LedgerEntry, newBalance float64) error
}
