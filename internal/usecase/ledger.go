package usecase

import (
	"context"
	"errors"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LedgerUsecase struct {
	walletRepo repository.WalletRepository
	payoutRepo repository.PayoutRepository
	db         *gorm.DB
}

type RequestPayoutInput struct {
	UserID                       string
	Amount                       float64
	DestinationBankCode          string
	DestinationAccountNumber     string
	DestinationAccountHolderName string
}

func NewLedgerUsecase(wr repository.WalletRepository, pr repository.PayoutRepository, db *gorm.DB) *LedgerUsecase {
	return &LedgerUsecase{
		walletRepo: wr,
		payoutRepo: pr,
		db:         db,
	}
}

// CreateWalletForUser dipanggil saat user baru register
func (uc *LedgerUsecase) CreateWalletForUser(ctx context.Context, user *domain.User) error {
	wallet := &domain.Wallet{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return uc.walletRepo.Create(ctx, wallet)
}

func (uc *LedgerUsecase) CreditDonationToWallet(ctx context.Context, transaction *domain.Transaction) error {
	// TODO: Di dunia nyata, `amount` di sini seharusnya `net_amount` setelah dipotong biaya platform.
	amountToCredit := transaction.Amount

	wallet, err := uc.walletRepo.FindByUserID(ctx, transaction.CreatorID)
	if err != nil {
		return err
	}

	ledgerEntry := &domain.LedgerEntry{
		ID:            uuid.NewString(),
		WalletID:      wallet.ID,
		TransactionID: transaction.ID,
		Amount:        amountToCredit,
		Type:          "donation_credit",
		CreatedAt:     time.Now(),
	}

	newBalance := wallet.Balance + amountToCredit
	tx := uc.db.Begin()
	if err := uc.walletRepo.CreateLedgerAndAndUpdateWallet(ctx, tx, ledgerEntry, newBalance); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (uc *LedgerUsecase) RequestPayout(ctx context.Context, input RequestPayoutInput) (*domain.Payout, error) {
	wallet, err := uc.walletRepo.FindByUserID(ctx, input.UserID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	// Validasi: Saldo harus mencukupi
	if wallet.Balance < input.Amount {
		return nil, errors.New("insufficient balance")
	}

	// Validasi: Jumlah penarikan harus lebih dari 0
	if input.Amount <= 0 {
		return nil, errors.New("payout amount must be positive")
	}

	// TODO: Anda bisa menambahkan validasi lain seperti jumlah penarikan minimum.

	payout := &domain.Payout{
		ID:                           uuid.NewString(),
		CreatorID:                    input.UserID,
		WalletID:                     wallet.ID,
		Amount:                       input.Amount,
		Status:                       "pending",
		DestinationBankCode:          input.DestinationBankCode,
		DestinationAccountNumber:     input.DestinationAccountNumber,
		DestinationAccountHolderName: input.DestinationAccountHolderName,
		CreatedAt:                    time.Now(),
		UpdatedAt:                    time.Now(),
	}

	// Mulai database transaction
	tx := uc.db.Begin()

	// 1. Buat Payout Request
	if err := tx.Create(payout).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 2. Buat Ledger Entry untuk mendebit saldo
	ledgerEntry := &domain.LedgerEntry{
		ID:       uuid.NewString(),
		WalletID: wallet.ID,
		// Kita tidak menautkan ke transaction_id karena ini bukan dari donasi
		Amount:    -input.Amount, // <-- Perhatikan nilai negatif
		Type:      "payout_debit",
		CreatedAt: time.Now(),
	}
	if err := tx.Create(ledgerEntry).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 3. Update saldo di wallet
	newBalance := wallet.Balance - input.Amount
	if err := tx.Model(&domain.Wallet{}).Where("id = ?", wallet.ID).Update("balance", newBalance).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Jika semua berhasil, commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	if err := uc.payoutRepo.Save(ctx, payout); err != nil {
		tx.Rollback()
		return nil, err
	}

	// TODO: Di dunia nyata, proses pengiriman uang ke Xendit akan dipicu di sini,
	// kemungkinan oleh proses admin atau job terpisah. Untuk saat ini, request hanya dicatat.

	return payout, nil
}
