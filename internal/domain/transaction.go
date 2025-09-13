package domain

import "time"

type Transaction struct {
	ID                   string
	CreatorID            string
	DonorName            string
	Amount               float64
	Message              string
	Status               string
	PaymentGateway       string
	GatewayTransactionID string
	PaymentURL           string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
