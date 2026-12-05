package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"microservice/common/broker"
	apperr "microservice/common/errors"
	"microservice/common/events"
	"microservice/sales-service/models"
	"microservice/sales-service/storage"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type puppyInternal struct {
	ID     string  `json:"id"`
	Status string  `json:"status"`
	Price  float64 `json:"price"`
}

type paymentResponse struct {
	ID         string  `json:"id"`
	Status     string  `json:"status"`
	PaymentURL string  `json:"paymentUrl"`
	Amount     float64 `json:"amount"`
}

type Handler struct {
	store      *storage.Storage
	broker     *broker.Broker
	catalogURL string
	paymentURL string
}

func New(store *storage.Storage, b *broker.Broker, catalogURL, paymentURL string) *Handler {
	return &Handler{store: store, broker: b, catalogURL: catalogURL, paymentURL: paymentURL}
}

// === Синхронное взаимодействие #1: GET /internal/v1/puppies/{id} ===
func (h *Handler) fetchPuppy(id string) (*puppyInternal, int, error) {
	resp, err := http.Get(h.catalogURL + "/internal/v1/puppies/" + id)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, http.StatusNotFound, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("catalog returned %d", resp.StatusCode)
	}
	var p puppyInternal
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, 0, err
	}
	return &p, http.StatusOK, nil
}

// === Синхронное взаимодействие #2: POST /internal/v1/payments ===
func (h *Handler) createPayment(amount float64, currency, reservationID, idemKey, simulateStatus string) (*paymentResponse, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"amount":        amount,
		"currency":      currency,
		"description":   "Бронь щенка",
		"reservationId": reservationID,
		"simulateStatus": simulateStatus,
	})
	req, _ := http.NewRequest("POST", h.paymentURL+"/internal/v1/payments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idemKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("payment returned %d: %s", resp.StatusCode, string(b))
	}
	var p paymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// === Синхронное взаимодействие #3: PATCH /internal/v1/puppies/{id}/status ===
func (h *Handler) updatePuppyStatus(id, status string) error {
	body, _ := json.Marshal(map[string]string{"status": status})
	req, _ := http.NewRequest("PATCH", h.catalogURL+"/internal/v1/puppies/"+id+"/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("catalog returned %d", resp.StatusCode)
	}
	return nil
}

// CreateReservation — публичный endpoint
func (h *Handler) CreateReservation(w http.ResponseWriter, r *http.Request) {
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		apperr.BadRequest(w, "Idempotency-Key header is required")
		return
	}

	// Идемпотентность
	if existing := h.store.FindByKey(idemKey); existing != nil {
		log.Printf("[sales] idempotent hit: key=%s", idemKey)
		httpJSON(w, http.StatusOK, existing)
		return
	}

	var req struct {
		PuppyID string `json:"puppyId"`
		SimulateStatus string `json:"simulateStatus,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.BadRequest(w, "Invalid request body")
		return
	}

	// Шаг 1: проверка щенка (синхронный вызов catalog-service)
	puppy, status, err := h.fetchPuppy(req.PuppyID)
	if err != nil {
		apperr.BadGateway(w, "catalog-service unavailable")
		return
	}
	if status == http.StatusNotFound || puppy == nil {
		apperr.NotFound(w, "Puppy not found")
		return
	}
	if puppy.Status != "AVAILABLE" {
		apperr.Conflict(w, "Puppy is not available")
		return
	}

	// Шаг 2: резервируем щенка (синхронный вызов catalog-service)
	if err := h.updatePuppyStatus(req.PuppyID, "RESERVED"); err != nil {
		apperr.BadGateway(w, "failed to reserve puppy")
		return
	}

	// Шаг 3: создаём инвойс (синхронный вызов payment-service)
	payment, err := h.createPayment(puppy.Price, "RUB", "", idemKey, req.SimulateStatus)
	if err != nil {
		// Компенсация: возвращаем щенка в AVAILABLE
		_ = h.updatePuppyStatus(req.PuppyID, "AVAILABLE")
		apperr.BadGateway(w, "payment-service unavailable")
		return
	}

	// Шаг 4: сохраняем бронь
	reservation := &models.Reservation{
		ID:             uuid.New().String(),
		PuppyID:        req.PuppyID,
		Status:         "PENDING_PAYMENT",
		PaymentURL:     payment.PaymentURL,
		ExpiresAt:      time.Now().Add(15 * time.Minute).UTC(),
		CreatedAt:      time.Now().UTC(),
		ClientID:       "client-123", // В реальности — из JWT
		PaymentID:      payment.ID,
		IdempotencyKey: idemKey,
	}
	h.store.Save(reservation)

	// === Асинхронное взаимодействие #1: публикуем puppy.reserved ===
	env, err := events.NewEnvelope(events.EventTypePuppyReserved, events.PuppyReservedPayload{
		ReservationID: reservation.ID,
		PuppyID:       req.PuppyID,
		ClientID:      reservation.ClientID,
		Amount:        puppy.Price,
		Currency:      "RUB",
	})
	if err == nil {
		if err := h.broker.Publish(events.TopicSalesEvents, env); err != nil {
			log.Printf("[sales] publish failed: %v", err)
		}
	}

	httpJSON(w, http.StatusCreated, reservation)
}

func (h *Handler) GetReservations(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("clientId")
	if clientID == "" {
		apperr.BadRequest(w, "clientId is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 1 || size > 100 {
		size = 20
	}

	items, total := h.store.ListByClient(clientID, page, size)
	httpJSON(w, http.StatusOK, map[string]interface{}{
		"content":       items,
		"page":          page,
		"size":          size,
		"totalElements": total,
	})
}

func (h *Handler) GetReservationByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	res := h.store.Get(id)
	if res == nil {
		apperr.NotFound(w, "Reservation not found")
		return
	}
	httpJSON(w, http.StatusOK, res)
}

func (h *Handler) PatchReservationStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req struct {
		Status  string `json:"status"`
		EventID string `json:"eventId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.BadRequest(w, "Invalid body")
		return
	}
	if !h.store.UpdateStatus(id, req.Status) {
		apperr.NotFound(w, "Reservation not found")
		return
	}
	w.WriteHeader(http.StatusOK)
}