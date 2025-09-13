package domain

import "time"

type Wallet struct {
	ID        string
	UserID    string
	Balance   float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

type LedgerEntry struct {
	ID            string
	WalletID      string
	TransactionID string
	Amount        float64
	Type          string
	CreatedAt     time.Time
}
