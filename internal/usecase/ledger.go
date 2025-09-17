package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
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

func (uc *LedgerUsecase) GetDonationsForCreator(context context.Context, s string) (any, any) {
	panic("unimplemented")
}

type RequestPayoutInput struct {
	UserID                       string
	Amount                       float64
	DestinationBankCode          string
	DestinationAccountNumber     string
	DestinationAccountHolderName string
}

type xenditDisbursementResponse struct {
	ID            string `json:"id"`
	FailureCode   string `json:"failure_code"`
	FailureReason string `json:"failure_reason"`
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

func (uc *LedgerUsecase) GetWalletByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	return uc.walletRepo.FindByUserID(ctx, userID)
}

func (uc *LedgerUsecase) GetPayoutHistoryForUser(ctx context.Context, userID string) ([]domain.Payout, error) {
	// Memanggil metode repository yang sudah kita siapkan sebelumnya
	return uc.payoutRepo.FindByCreatorID(ctx, userID)
}

func (uc *LedgerUsecase) GetAllPendingPayouts(ctx context.Context) ([]domain.Payout, error) {
	return uc.payoutRepo.FindAllPending(ctx)
}

// ApproveAndProcessPayout memproses persetujuan payout oleh admin
func (uc *LedgerUsecase) ApproveAndProcessPayout(ctx context.Context, payoutID string) (*domain.Payout, error) {
	// 1. Ambil data payout dari database
	payout, err := uc.payoutRepo.FindByID(ctx, payoutID)
	if err != nil {
		return nil, errors.New("payout request not found")
	}

	// 2. Validasi status, pastikan hanya yang 'pending' yang bisa diproses
	if payout.Status != "pending" {
		return nil, fmt.Errorf("payout request with id %s is already processed or failed", payoutID)
	}

	// 3. Update status menjadi 'processing' sebagai "lock" untuk mencegah proses ganda
	payout.Status = "processing"
	payout.UpdatedAt = time.Now()
	if err := uc.payoutRepo.Update(ctx, payout); err != nil {
		return nil, err
	}

	// 4. Panggil API Disbursement Xendit
	reqBody := map[string]interface{}{
		"external_id":         "payout-" + payout.ID,
		"amount":              payout.Amount,
		"bank_code":           payout.DestinationBankCode,
		"account_holder_name": payout.DestinationAccountHolderName,
		"account_number":      payout.DestinationAccountNumber,
		"description":         "Payout for creator " + payout.CreatorID,
	}
	jsonData, _ := json.Marshal(reqBody)

	url := "https://api.xendit.co/disbursements"
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(os.Getenv("XENDIT_SECRET_KEY"), "")
	req.Header.Set("Idempotency-Key", "payout-idem-"+payout.ID)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		// Jika request ke Xendit gagal total
		payout.Status = "failed"
		errMsg := err.Error()
		payout.FailureReason = &errMsg
		uc.payoutRepo.Update(ctx, payout)
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusCreated {
		var xenditResp xenditDisbursementResponse
		json.Unmarshal(respBody, &xenditResp)

		payout.Status = "completed"
		payout.GatewayDisbursementID = &xenditResp.ID
	} else {
		// Jika Xendit mengembalikan error
		var xenditErrorResp xenditDisbursementResponse
		json.Unmarshal(respBody, &xenditErrorResp)

		payout.Status = "failed"
		failureMsg := fmt.Sprintf("Xendit Error (%s): %s", xenditErrorResp.FailureCode, xenditErrorResp.FailureReason)
		payout.FailureReason = &failureMsg

		// PENTING: Kembalikan dana ke wallet kreator karena disbursement gagal
		log.Printf("Disbursement failed for payout %s. Refunding amount %f to wallet %s", payout.ID, payout.Amount, payout.WalletID)
		uc.refundFailedPayout(ctx, payout)
	}

	payout.UpdatedAt = time.Now()
	if err := uc.payoutRepo.Update(ctx, payout); err != nil {
		return nil, err
	}

	return payout, nil
}

func (uc *LedgerUsecase) refundFailedPayout(ctx context.Context, payout *domain.Payout) {
	wallet, err := uc.walletRepo.FindByUserID(ctx, payout.CreatorID)
	if err != nil {
		log.Printf("CRITICAL: Failed to find wallet to refund for payout %s: %v", payout.ID, err)
		return
	}

	// Buat ledger entry untuk pengembalian dana
	ledgerEntry := &domain.LedgerEntry{
		ID:       uuid.NewString(),
		WalletID: wallet.ID,
		// Tautkan ke Payout ID di kolom transaction_id untuk audit
		// Perlu modifikasi skema jika ingin tautan langsung
		TransactionID: "payout_refund_" + payout.ID,
		Amount:        payout.Amount,     // Nilai positif untuk mengembalikan
		Type:          "payout_reversal", // Tipe baru
		CreatedAt:     time.Now(),
	}

	newBalance := wallet.Balance + payout.Amount

	// Gunakan transaction database
	tx := uc.db.Begin()
	if err := uc.walletRepo.CreateLedgerAndAndUpdateWallet(ctx, tx, ledgerEntry, newBalance); err != nil {
		tx.Rollback()
		log.Printf("CRITICAL: Failed to execute refund transaction for payout %s: %v", payout.ID, err)
		return
	}
	tx.Commit()
}
