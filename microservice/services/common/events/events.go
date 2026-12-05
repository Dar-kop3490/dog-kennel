package events

import (
	"encoding/json"
	"time"

	"microservice/common/broker"

	"github.com/google/uuid"
)

// Топики (согласно OpenAPI)
const (
	TopicSalesEvents   = "sales-events"
	TopicPaymentEvents = "payment-events"
)

// Типы событий
const (
	EventTypePuppyReserved    = "puppy.reserved"
	EventTypePuppyExpired     = "puppy.expired"
	EventTypePaymentCompleted = "payment.completed"
	EventTypePaymentFailed    = "payment.failed"
)

// === Payloads (по OpenAPI) ===

type PuppyReservedPayload struct {
	ReservationID string  `json:"reservationId"`
	PuppyID       string  `json:"puppyId"`
	ClientID      string  `json:"clientId"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
}

type PuppyExpiredPayload struct {
	ReservationID string `json:"reservationId"`
	PuppyID       string `json:"puppyId"`
}

type PaymentCompletedPayload struct {
	PaymentID     string  `json:"paymentId"`
	ReservationID string  `json:"reservationId,omitempty"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
}

type PaymentFailedPayload struct {
	PaymentID     string `json:"paymentId"`
	ReservationID string `json:"reservationId,omitempty"`
	Reason        string `json:"reason"` // insufficient_funds, card_declined, timeout, fraud
}

// NewEnvelope создаёт конверт события
func NewEnvelope(eventType string, payload interface{}) (broker.Envelope, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return broker.Envelope{}, err
	}
	return broker.Envelope{
		EventID:       uuid.New().String(),
		EventType:     eventType,
		SchemaVersion: 1,
		OccurredAt:    time.Now().UTC(),
		Payload:       data,
	}, nil
}

// DecodePayload — универсальный декодер payload в нужный тип
func DecodePayload(env broker.Envelope, dst interface{}) error {
	return json.Unmarshal(env.Payload, dst)
}