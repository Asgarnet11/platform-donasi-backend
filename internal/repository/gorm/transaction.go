package gorm

import (
	"context"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"

	"gorm.io/gorm"
)

type gormTransactionRepository struct {
	db *gorm.DB
}

func NewGormTransactionRepository(db *gorm.DB) repository.TransactionRepository {
	return &gormTransactionRepository{db: db}
}

func (r *gormTransactionRepository) FindByCreatorID(ctx context.Context, creatorID string) ([]domain.Transaction, error) {
	var transactions []domain.Transaction
	// Urutkan dari yang terbaru
	err := r.db.WithContext(ctx).Where("creator_id = ?", creatorID).Order("created_at desc").Find(&transactions).Error
	return transactions, err
}

func (r *gormTransactionRepository) Save(ctx context.Context, transaction *domain.Transaction) error {
	return r.db.WithContext(ctx).Create(transaction).Error
}

func (r *gormTransactionRepository) FindByID(ctx context.Context, id string) (*domain.Transaction, error) {
	var transaction domain.Transaction
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&transaction).Error; err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *gormTransactionRepository) Update(ctx context.Context, transaction *domain.Transaction) error {
	return r.db.WithContext(ctx).Save(transaction).Error
}
