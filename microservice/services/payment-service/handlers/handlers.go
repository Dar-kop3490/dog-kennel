package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"microservice/common/broker"
	apperr "microservice/common/errors"
	"microservice/common/events"
	"microservice/payment-service/models"
	"microservice/payment-service/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	store  *storage.Storage
	broker *broker.Broker
}

func New(store *storage.Storage, b *broker.Broker) *Handler {
	return &Handler{store: store, broker: b}
}

func (h *Handler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p := h.store.Get(id)
	if p == nil {
		apperr.NotFound(w, "Payment not found")
		return
	}
	httpJSON(w, http.StatusOK, p)
}

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		apperr.BadRequest(w, "Idempotency-Key header is required")
		return
	}

	// Идемпотентность: если уже создавали — возвращаем существующий
	if existing := h.store.FindByKey(idemKey); existing != nil {
		log.Printf("[payment] idempotent hit: key=%s paymentId=%s", idemKey, existing.ID)
		httpJSON(w, http.StatusOK, existing)
		return
	}

	var req models.CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.BadRequest(w, "Invalid request body")
		return
	}
	if req.Amount <= 0 {
		apperr.BadRequest(w, "Amount must be positive")
		return
	}

	payment := &models.Payment{
		ID:              uuid.New().String(),
		Status:          "PENDING",
		Amount:          req.Amount,
		Currency:        req.Currency,
		PaymentURL:      "https://pay.example.com/checkout/" + uuid.New().String(),
		CreatedAt:       time.Now().UTC(),
		CallbackURL:     req.CallbackURL,
		ReservationID:   req.ReservationID,
		IdempotencyKey:  idemKey,
		SimulateStatus: req.SimulateStatus,
	}
	h.store.Save(payment)

	go h.simulatePayment(payment, req.SimulateStatus)

	httpJSON(w, http.StatusCreated, payment)
}

func (h *Handler) simulatePayment(p *models.Payment, simulate string) {
	time.Sleep(2 * time.Second)

	var eventType string
	var payload interface{}

	switch simulate {
	case "failed":
		h.store.UpdateStatus(p.ID, "FAILED")
		eventType = events.EventTypePaymentFailed
		payload = events.PaymentFailedPayload{
			PaymentID:     p.ID,
			ReservationID: p.ReservationID,
			Reason:        "card_declined",
		}
	default:
		now := time.Now().UTC()
		h.store.UpdateStatus(p.ID, "COMPLETED")
		p.CompletedAt = &now
		eventType = events.EventTypePaymentCompleted
		payload = events.PaymentCompletedPayload{
			PaymentID:     p.ID,
			ReservationID: p.ReservationID,
			Amount:        p.Amount,
			Currency:      p.Currency,
		}
	}

	env, err := events.NewEnvelope(eventType, payload)
	if err != nil {
		log.Printf("[payment] failed to build envelope: %v", err)
		return
	}
	if err := h.broker.Publish(events.TopicPaymentEvents, env); err != nil {
		log.Printf("[payment] failed to publish: %v", err)
	}
}

func (h *Handler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p := h.store.Get(id)
	if p == nil {
		apperr.NotFound(w, "Payment not found")
		return
	}
	h.store.UpdateStatus(id, "REFUNDED")
	w.WriteHeader(http.StatusAccepted)
}