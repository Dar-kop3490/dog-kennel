package handlers

import (
	"log"

	"microservice/common/broker"
	"microservice/common/events"
	"microservice/sales-service/models"
)

// HandlePaymentEvent — обработчик событий из payment-events (асинхронное взаимодействие #2)
func (h *Handler) HandlePaymentEvent(env broker.Envelope) {
	// Идемпотентность обработки событий
	if h.store.IsEventProcessed(env.EventID) {
		log.Printf("[sales] event %s already processed, skip", env.EventID)
		return
	}

	switch env.EventType {
	case events.EventTypePaymentCompleted:
		h.onPaymentCompleted(env)
	case events.EventTypePaymentFailed:
		h.onPaymentFailed(env)
	default:
		log.Printf("[sales] unknown event type: %s", env.EventType)
		return
	}
	h.store.MarkEventProcessed(env.EventID)
}

func (h *Handler) onPaymentCompleted(env broker.Envelope) {
	var payload events.PaymentCompletedPayload
	if err := events.DecodePayload(env, &payload); err != nil {
		log.Printf("[sales] decode payload: %v", err)
		return
	}

	// Ищем бронь по paymentId
	reservation := h.findByPaymentID(payload.PaymentID)
	if reservation == nil {
		log.Printf("[sales] reservation not found for payment %s", payload.PaymentID)
		return
	}

	// Обновляем статус брони
	h.store.UpdateStatus(reservation.ID, "CONFIRMED")

	// === Синхронное взаимодействие #4: помечаем щенка как SOLD ===
	if err := h.updatePuppyStatus(reservation.PuppyID, "SOLD"); err != nil {
		log.Printf("[sales] failed to mark puppy as SOLD: %v", err)
		return
	}
	log.Printf("[sales] reservation %s confirmed, puppy %s -> SOLD", reservation.ID, reservation.PuppyID)
}

func (h *Handler) onPaymentFailed(env broker.Envelope) {
	var payload events.PaymentFailedPayload
	if err := events.DecodePayload(env, &payload); err != nil {
		log.Printf("[sales] decode payload: %v", err)
		return
	}

	reservation := h.findByPaymentID(payload.PaymentID)
	if reservation == nil {
		return
	}

	// КОМПЕНСИРУЮЩЕЕ ДЕЙСТВИЕ: отменяем бронь
	h.store.UpdateStatus(reservation.ID, "CANCELLED")

	// Возвращаем щенка в AVAILABLE
	if err := h.updatePuppyStatus(reservation.PuppyID, "AVAILABLE"); err != nil {
		log.Printf("[sales] compensation failed: %v", err)
		return
	}

	// === Асинхронное взаимодействие #3: публикуем puppy.expired (для уведомления) ===
	envOut, err := events.NewEnvelope(events.EventTypePuppyExpired, events.PuppyExpiredPayload{
		ReservationID: reservation.ID,
		PuppyID:       reservation.PuppyID,
	})
	if err == nil {
		_ = h.broker.Publish(events.TopicSalesEvents, envOut)
	}

	log.Printf("[sales] reservation %s cancelled (payment failed: %s), puppy %s -> AVAILABLE",
		reservation.ID, payload.Reason, reservation.PuppyID)
}

func (h *Handler) findByPaymentID(paymentID string) *models.Reservation {
	// Простой линейный поиск (в реальности — индекс)
	items, _ := h.store.ListByClient("client-123", 0, 1000)
	for _, r := range items {
		if r.PaymentID == paymentID {
			return r
		}
	}
	return nil
}