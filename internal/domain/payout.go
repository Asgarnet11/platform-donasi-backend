package domain

import "time"

type Payout struct {
	ID                           string
	CreatorID                    string
	WalletID                     string
	Amount                       float64
	Status                       string
	DestinationBankCode          string
	DestinationAccountNumber     string
	DestinationAccountHolderName string
	GatewayDisbursementID        *string
	FailureReason                *string
	CreatedAt                    time.Time
	UpdatedAt                    time.Time
}
