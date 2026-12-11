package handlers

import (
	"encoding/json"
	"microservice/common/broker"
	"microservice/common/events"
	"microservice/notification-service/storage"
	"testing"
)

// mockBroker — заглушка брокера
type mockBroker struct{}

func (m *mockBroker) Publish(topic string, env broker.Envelope) error { return nil }
func (m *mockBroker) Subscribe(topic string, handler func(broker.Envelope)) error { return nil }
func (m *mockBroker) Close() {}

// TestHandleSalesEvent_PuppyReserved проверяет асинхронное взаимодействие:
// когда sales-service публикует событие puppy.reserved в NATS,
// notification-service должен получить его и создать SMS-уведомление.
// Это демонстрирует работу event-driven архитектуры.
func TestHandleSalesEvent_PuppyReserved(t *testing.T) {
	store := storage.NewInMemory()
	h := &Handler{store: store, broker: &mockBroker{}}

	// Имитируем событие из NATS: щенок забронирован
	payload, _ := json.Marshal(events.PuppyReservedPayload{
		ReservationID: "res-1",
		PuppyID:       "puppy-1",
		ClientID:      "client-123",
		Amount:        50000,
		Currency:      "RUB",
	})
	env := broker.Envelope{
		EventID:       "event-reserved-1",
		EventType:     events.EventTypePuppyReserved,
		SchemaVersion: 1,
		Payload:       payload,
	}

	// Обрабатываем событие
	h.HandleSalesEvent(env)

	// Проверка 1: должно быть создано уведомление
	notifications, total := store.ListByClient("client-123", 0, 20)
	if total != 1 {
		t.Fatalf("ожидалось 1 уведомление, получено %d", total)
	}

	// Проверка 2: канал должен быть SMS
	if notifications[0].Channel != "SMS" {
		t.Errorf("ожидался канал SMS, получен %s", notifications[0].Channel)
	}

	// Проверка 3: должен использоваться правильный шаблон
	if notifications[0].TemplateCode != "PUPPY_RESERVED" {
		t.Errorf("ожидался шаблон PUPPY_RESERVED, получен %s", notifications[0].TemplateCode)
	}

	// Проверка 4: статус должен быть SENT (успешно отправлено)
	if notifications[0].Status != "SENT" {
		t.Errorf("ожидался статус SENT, получен %s", notifications[0].Status)
	}
}