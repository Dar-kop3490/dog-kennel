package models

import "time"

type Payment struct {
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	Amount      float64    `json:"amount"`
	Currency    string     `json:"currency"`
	PaymentURL  string     `json:"paymentUrl,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	// Внутренние поля (не отдаём клиенту)
	CallbackURL     string `json:"-"`
	ReservationID   string `json:"-"`
	IdempotencyKey  string `json:"-"`
	SimulateStatus string `json:"simulateStatus,omitempty"`
}

type CreatePaymentRequest struct {
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Description   string  `json:"description"`
	CallbackURL   string  `json:"callbackUrl,omitempty"`
	ReservationID string  `json:"reservationId,omitempty"`
	SimulateStatus string `json:"simulateStatus,omitempty"`
}