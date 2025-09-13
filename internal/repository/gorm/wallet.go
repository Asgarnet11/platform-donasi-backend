package gorm

import (
	"context"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"

	"gorm.io/gorm"
)

type gormWalletRepository struct {
	db *gorm.DB
}

func NewGormWalletRepository(db *gorm.DB) repository.WalletRepository {
	return &gormWalletRepository{db: db}
}

func (r *gormWalletRepository) FindByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	var wallet domain.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *gormWalletRepository) Create(ctx context.Context, wallet *domain.Wallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

func (r *gormWalletRepository) CreateLedgerAndAndUpdateWallet(ctx context.Context, tx *gorm.DB, entry *domain.LedgerEntry, newBalance float64) error {
	// Buat ledger entry
	if err := tx.WithContext(ctx).Create(entry).Error; err != nil {
		return err
	}
	// Update balance di wallet
	if err := tx.WithContext(ctx).Model(&domain.Wallet{}).Where("id = ?", entry.WalletID).Update("balance", newBalance).Error; err != nil {
		return err
	}
	return nil
}
