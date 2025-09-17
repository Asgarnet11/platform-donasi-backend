package repository

// CreateInvoiceInput adalah data yang dibutuhkan untuk membuat invoice
type CreateInvoiceInput struct {
	TransactionID string
	Amount        float64
	CreatorName   string
	DonorName     string
	DonorEmail    string // Opsional
}

// CreateInvoiceOutput adalah data yang dikembalikan setelah invoice dibuat
type CreateInvoiceOutput struct {
	GatewayTransactionID string
	PaymentURL           string
}

// Gateway adalah interface universal untuk semua payment gateway
type Gateway interface {
	// Membuat invoice atau permintaan pembayaran
	CreateInvoice(input CreateInvoiceInput) (*CreateInvoiceOutput, error)
	// (Nantinya kita bisa tambahkan metode lain seperti CreateDisbursement untuk payout)
}
