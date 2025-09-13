package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"

	// "platform-donasi/backend/internal/usecase"
	"time"

	"log"

	"github.com/google/uuid"
)

type TransactionUsecase struct {
	userRepo      repository.UserRepository
	transRepo     repository.TransactionRepository
	ledgerUsecase *LedgerUsecase
}

type xenditInvoiceRequest struct {
	ExternalID  string  `json:"external_id"`
	Amount      float32 `json:"amount"`
	Description string  `json:"description"`
}

type xenditInvoiceResponse struct {
	ID         string `json:"id"`
	InvoiceURL string `json:"invoice_url"`
	Status     string `json:"status"`
}

type CreateDonationInput struct {
	CreatorDisplayName string
	DonorName          string
	Amount             float64
	Message            string
}

type XenditCallbackPayload struct {
	ID         string  `json:"id"`
	ExternalID string  `json:"external_id"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"` // Akan berisi "PAID"
}

func NewTransactionUsecase(ur repository.UserRepository, tr repository.TransactionRepository, lu *LedgerUsecase) *TransactionUsecase {
	return &TransactionUsecase{
		userRepo:      ur,
		transRepo:     tr,
		ledgerUsecase: lu,
	}
}

func (uc *TransactionUsecase) CreateDonation(ctx context.Context, input CreateDonationInput) (string, error) {
	creator, err := uc.userRepo.FindByDisplayName(ctx, input.CreatorDisplayName)
	if err != nil {
		return "", errors.New("creator not found")
	}

	transaction := &domain.Transaction{
		ID:             uuid.NewString(),
		CreatorID:      creator.ID,
		DonorName:      input.DonorName,
		Amount:         input.Amount,
		Message:        input.Message,
		Status:         "pending",
		PaymentGateway: "xendit",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 1. Siapkan body request dalam format JSON
	reqBody := xenditInvoiceRequest{
		ExternalID:  transaction.ID,
		Amount:      float32(transaction.Amount),
		Description: "Donasi untuk " + *creator.DisplayName,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// 2. Buat HTTP request baru
	url := "https://api.xendit.co/v2/invoices"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create http request: %w", err)
	}

	// 3. Set header yang diperlukan (Otentikasi)
	req.Header.Set("Content-Type", "application/json")
	// Otentikasi Basic Auth, username adalah secret key, password dikosongkan
	req.SetBasicAuth(os.Getenv("XENDIT_SECRET_KEY"), "")

	// 4. Kirim request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request to xendit: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("xendit returned an error: %s", string(respBody))
	}

	// 5. Decode response JSON dari Xendit
	var xenditResp xenditInvoiceResponse
	if err := json.Unmarshal(respBody, &xenditResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal xendit response: %w", err)
	}

	// 6. Simpan hasilnya ke database
	transaction.GatewayTransactionID = xenditResp.ID
	transaction.PaymentURL = xenditResp.InvoiceURL
	if err := uc.transRepo.Save(ctx, transaction); err != nil {
		return "", err
	}

	return transaction.PaymentURL, nil
}

func (uc *TransactionUsecase) ProcessPaymentCallback(ctx context.Context, payload XenditCallbackPayload) error {
	// 1. Cari transaksi di database kita menggunakan ExternalID dari Xendit
	transaction, err := uc.transRepo.FindByID(ctx, payload.ExternalID)
	if err != nil {
		return fmt.Errorf("transaction not found: %s", payload.ExternalID)
	}

	// 2. Lakukan validasi
	if transaction.Status == "paid" {
		// Transaksi sudah diproses, abaikan callback ini untuk mencegah duplikasi
		return nil
	}
	if payload.Status != "PAID" {
		// Jika statusnya bukan PAID, kita bisa update jadi 'failed' atau abaikan
		transaction.Status = "failed"
		return uc.transRepo.Update(ctx, transaction)
	}

	// 3. Update status transaksi menjadi "paid"
	transaction.Status = "paid"
	transaction.UpdatedAt = time.Now()

	if err := uc.transRepo.Update(ctx, transaction); err != nil {
		return err
	}

	if err := uc.ledgerUsecase.CreditDonationToWallet(ctx, transaction); err != nil {
		// Handle error, mungkin kirim notifikasi ke admin
		log.Printf("CRITICAL: Failed to credit wallet for transaction %s: %v", transaction.ID, err)
		return err
	}

	// TODO: Di sinilah kita akan menambahkan logika untuk memasukkan
	// dana ke saldo/wallet kreator pada langkah selanjutnya.

	return nil
}
