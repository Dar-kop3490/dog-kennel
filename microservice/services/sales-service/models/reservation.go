package models

import "time"

type Reservation struct {
	ID         string    `json:"id"`
	PuppyID    string    `json:"puppyId"`
	Status     string    `json:"status"` // PENDING_PAYMENT, CONFIRMED, CANCELLED, EXPIRED
	PaymentURL string    `json:"paymentUrl,omitempty"`
	ExpiresAt  time.Time `json:"expiresAt"`
	CreatedAt  time.Time `json:"createdAt"`
	// Внутренние
	ClientID       string `json:"-"`
	PaymentID      string `json:"-"`
	IdempotencyKey string `json:"-"`
}