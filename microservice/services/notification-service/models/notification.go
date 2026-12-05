package models

import "time"

type Notification struct {
	ID           string     `json:"id"`
	Channel      string     `json:"channel"` // SMS, EMAIL
	Recipient    string     `json:"recipient"`
	TemplateCode string     `json:"templateCode"`
	Status       string     `json:"status"` // PENDING, SENT, DELIVERED, FAILED
	CreatedAt    time.Time  `json:"createdAt"`
	SentAt       *time.Time `json:"sentAt,omitempty"`
	// Внутреннее
	ClientID string `json:"-"`
}