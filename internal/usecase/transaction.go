package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"
	"time"

	"github.com/google/uuid"
)

// TransactionUsecase menangani semua logika bisnis yang terkait dengan transaksi donasi.
type TransactionUsecase struct {
	userRepo        repository.UserRepository
	transRepo       repository.TransactionRepository
	ledgerUsecase   *LedgerUsecase
	paymentGateways map[string]repository.Gateway // Menyimpan semua gateway yang tersedia
}

// NewTransactionUsecase membuat instance TransactionUsecase baru.
// Sekarang menerima map dari semua payment gateway yang didukung.
func NewTransactionUsecase(
	ur repository.UserRepository,
	tr repository.TransactionRepository,
	lu *LedgerUsecase,
	gateways map[string]repository.Gateway,
) *TransactionUsecase {
	return &TransactionUsecase{
		userRepo:        ur,
		transRepo:       tr,
		ledgerUsecase:   lu,
		paymentGateways: gateways,
	}
}

// CreateDonationInput mendefinisikan data yang dibutuhkan untuk membuat donasi baru.
type CreateDonationInput struct {
	CreatorDisplayName string
	DonorName          string
	Amount             float64
	Message            string
	PaymentGateway     string // "xendit", "midtrans", dll.
}

// CreateDonation membuat catatan transaksi baru dan meminta invoice dari payment gateway yang dipilih.
func (uc *TransactionUsecase) CreateDonation(ctx context.Context, input CreateDonationInput) (string, error) {
	// 1. Pilih gateway dari map berdasarkan nama yang diberikan
	gateway, ok := uc.paymentGateways[input.PaymentGateway]
	if !ok {
		return "", errors.New("payment gateway not supported")
	}

	// 2. Temukan kreator yang dituju
	creator, err := uc.userRepo.FindByDisplayName(ctx, input.CreatorDisplayName)
	if err != nil {
		return "", errors.New("creator not found")
	}

	// 3. Buat objek transaksi awal
	transaction := &domain.Transaction{
		ID:             uuid.NewString(),
		CreatorID:      creator.ID,
		DonorName:      input.DonorName,
		Amount:         input.Amount,
		Message:        input.Message,
		Status:         "pending",
		PaymentGateway: input.PaymentGateway,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 4. Siapkan input untuk memanggil metode CreateInvoice dari interface universal
	invoiceInput := repository.CreateInvoiceInput{
		TransactionID: transaction.ID,
		Amount:        transaction.Amount,
		CreatorName:   *creator.DisplayName,
		DonorName:     transaction.DonorName,
	}
	invoiceOutput, err := gateway.CreateInvoice(invoiceInput)
	if err != nil {
		return "", fmt.Errorf("failed to create invoice from gateway: %w", err)
	}

	// 5. Lengkapi detail transaksi dengan respons dari gateway
	transaction.GatewayTransactionID = invoiceOutput.GatewayTransactionID
	transaction.PaymentURL = invoiceOutput.PaymentURL

	// 6. Simpan transaksi ke database
	if err := uc.transRepo.Save(ctx, transaction); err != nil {
		return "", fmt.Errorf("failed to save transaction: %w", err)
	}

	return transaction.PaymentURL, nil
}

// XenditCallbackPayload mendefinisikan struktur data yang diterima dari webhook Xendit.
type XenditCallbackPayload struct {
	ID         string  `json:"id"`
	ExternalID string  `json:"external_id"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"` // Akan berisi "PAID"
}

// ProcessPaymentCallback memproses notifikasi webhook dari payment gateway.
func (uc *TransactionUsecase) ProcessPaymentCallback(ctx context.Context, payload XenditCallbackPayload) error {
	// 1. Cari transaksi di database kita menggunakan ExternalID
	transaction, err := uc.transRepo.FindByID(ctx, payload.ExternalID)
	if err != nil {
		return fmt.Errorf("transaction not found with id: %s", payload.ExternalID)
	}

	// 2. Lakukan validasi untuk mencegah pemrosesan ganda atau status yang salah
	if transaction.Status == "paid" {
		log.Printf("Webhook ignored: Transaction %s already processed.", transaction.ID)
		return nil // Transaksi sudah lunas, abaikan callback ini.
	}
	if payload.Status != "PAID" {
		transaction.Status = "failed"
		log.Printf("Webhook received for transaction %s with non-PAID status: %s", transaction.ID, payload.Status)
		return uc.transRepo.Update(ctx, transaction)
	}

	// 3. Update status transaksi menjadi "paid"
	transaction.Status = "paid"
	transaction.UpdatedAt = time.Now()
	if err := uc.transRepo.Update(ctx, transaction); err != nil {
		return fmt.Errorf("failed to update transaction status for id %s: %w", transaction.ID, err)
	}

	// 4. Panggil LedgerUsecase untuk menambahkan saldo ke dompet kreator
	if err := uc.ledgerUsecase.CreditDonationToWallet(ctx, transaction); err != nil {
		// Ini adalah error kritis, karena pembayaran berhasil tapi saldo tidak masuk.
		// Perlu ada mekanisme logging atau alert untuk admin.
		log.Printf("CRITICAL: Failed to credit wallet for transaction %s: %v", transaction.ID, err)
		return fmt.Errorf("CRITICAL: payment successful but failed to credit wallet for transaction id %s: %w", transaction.ID, err)
	}

	log.Printf("Successfully processed payment for transaction %s", transaction.ID)
	return nil
}

func (uc *TransactionUsecase) GetDonationsForCreator(ctx context.Context, creatorID string) ([]domain.Transaction, error) {
	return uc.transRepo.FindByCreatorID(ctx, creatorID)
}
