package handlers

import (
	"encoding/json"
	"microservice/common/broker"
	"microservice/common/events"
	"microservice/sales-service/models"
	"microservice/sales-service/storage"
	"testing"
	"time"
)

// mockBroker для тестов (не публикует в реальный NATS)
type mockBroker struct {
	published []broker.Envelope
}

func (m *mockBroker) Publish(topic string, env broker.Envelope) error {
	m.published = append(m.published, env)
	return nil
}

func (m *mockBroker) Subscribe(topic string, handler func(broker.Envelope)) error {
	return nil
}

func (m *mockBroker) Close() {}

func TestOnPaymentCompleted_UpdatesReservationStatus(t *testing.T) {
	store := storage.NewInMemory()
	mb := &mockBroker{}
	h := &Handler{
		store:      store,
		broker:     mb,
		catalogURL: "http://localhost:8081",
		paymentURL: "http://localhost:8083",
	}

	// Создаём бронь с известным PaymentID
	reservation := &models.Reservation{
		ID:        "res-1",
		PuppyID:   "puppy-1",
		Status:    "PENDING_PAYMENT",
		PaymentID: "pay-1",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		CreatedAt: time.Now(),
		ClientID:  "client-123",
	}
	store.Save(reservation)

	// Формируем событие payment.completed
	payload, _ := json.Marshal(events.PaymentCompletedPayload{
		PaymentID:     "pay-1",
		ReservationID: "res-1",
		Amount:        50000,
		Currency:      "RUB",
	})
	env := broker.Envelope{
		EventID:       "event-1",
		EventType:     events.EventTypePaymentCompleted,
		SchemaVersion: 1,
		OccurredAt:    time.Now(),
		Payload:       payload,
	}

	// Обрабатываем событие
	h.HandlePaymentEvent(env)

	// Проверяем, что статус брони обновился
	updated := store.Get("res-1")
	if updated.Status != "CONFIRMED" {
		t.Errorf("ожидался статус CONFIRMED, получен %s", updated.Status)
	}
}

func TestHandlePaymentEvent_Idempotency(t *testing.T) {
	store := storage.NewInMemory()
	mb := &mockBroker{}
	h := &Handler{
		store:      store,
		broker:     mb,
		catalogURL: "http://localhost:8081",
		paymentURL: "http://localhost:8083",
	}

	reservation := &models.Reservation{
		ID:        "res-1",
		PuppyID:   "puppy-1",
		Status:    "PENDING_PAYMENT",
		PaymentID: "pay-1",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		CreatedAt: time.Now(),
	}
	store.Save(reservation)

	payload, _ := json.Marshal(events.PaymentCompletedPayload{
		PaymentID: "pay-1",
	})
	env := broker.Envelope{
		EventID:   "event-1",
		EventType: events.EventTypePaymentCompleted,
		Payload:   payload,
	}

	// Обрабатываем событие дважды с тем же eventId
	h.HandlePaymentEvent(env)
	h.HandlePaymentEvent(env)

	// Второй раз событие должно быть проигнорировано
	if !store.IsEventProcessed("event-1") {
		t.Error("событие должно быть помечено как обработанное")
	}
}