package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"platform-donasi/backend/internal/repository"
)

type xenditGateway struct {
	secretKey string
}

// NewXenditGateway membuat adapter baru untuk Xendit
func NewXenditGateway() repository.Gateway {
	return &xenditGateway{
		secretKey: os.Getenv("XENDIT_SECRET_KEY"),
	}
}

type xenditInvoiceRequest struct {
	ExternalID  string  `json:"external_id"`
	Amount      float32 `json:"amount"`
	Description string  `json:"description"`
}

type xenditInvoiceResponse struct {
	ID         string `json:"id"`
	InvoiceURL string `json:"invoice_url"`
}

func (g *xenditGateway) CreateInvoice(input repository.CreateInvoiceInput) (*repository.CreateInvoiceOutput, error) {
	reqBody := xenditInvoiceRequest{
		ExternalID:  input.TransactionID,
		Amount:      float32(input.Amount),
		Description: "Donasi untuk " + input.CreatorName,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := "https://api.xendit.co/v2/invoices"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(g.secretKey, "")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("xendit returned an error: %s", string(respBody))
	}

	var xenditResp xenditInvoiceResponse
	if err := json.Unmarshal(respBody, &xenditResp); err != nil {
		return nil, err
	}

	return &repository.CreateInvoiceOutput{
		GatewayTransactionID: xenditResp.ID,
		PaymentURL:           xenditResp.InvoiceURL,
	}, nil
}
