package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"microservice/common/broker"
	apperr "microservice/common/errors"
	"microservice/common/events"
	"microservice/notification-service/models"
	"microservice/notification-service/storage"

	"github.com/google/uuid"
)

type Handler struct {
	store  *storage.Storage
	broker *broker.Broker
}

func New(store *storage.Storage, b *broker.Broker) *Handler {
	return &Handler{store: store, broker: b}
}

func (h *Handler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("clientId")
	if clientID == "" {
		apperr.BadRequest(w, "clientId is required")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if size < 1 {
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

func (h *Handler) SendNotification(w http.ResponseWriter, r *http.Request) {
	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		apperr.BadRequest(w, "Idempotency-Key header is required")
		return
	}

	var req struct {
		Channel      string            `json:"channel"`
		Recipient    string            `json:"recipient"`
		TemplateCode string            `json:"templateCode"`
		Params       map[string]string `json:"params,omitempty"`
		ClientID     string            `json:"clientId,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		apperr.BadRequest(w, "Invalid body")
		return
	}
	if req.Channel != "SMS" && req.Channel != "EMAIL" {
		apperr.BadRequest(w, "Invalid channel")
		return
	}

	n := &models.Notification{
		ID:           uuid.New().String(),
		Channel:      req.Channel,
		Recipient:    req.Recipient,
		TemplateCode: req.TemplateCode,
		Status:       "PENDING",
		CreatedAt:    time.Now().UTC(),
		ClientID:     req.ClientID,
	}
	h.store.Save(n)

	// Имитация отправки
	go func() {
		time.Sleep(500 * time.Millisecond)
		log.Printf("[notification] SENT %s to %s (template=%s)", n.Channel, n.Recipient, n.TemplateCode)
	}()

	w.WriteHeader(http.StatusAccepted)
}

// HandleSalesEvent — обработчик событий из sales-events (асинхронное взаимодействие #3, #4)
func (h *Handler) HandleSalesEvent(env broker.Envelope) {
	switch env.EventType {
	case events.EventTypePuppyReserved:
		var p events.PuppyReservedPayload
		if err := events.DecodePayload(env, &p); err != nil {
			return
		}
		log.Printf("[notification] puppy.reserved -> send SMS to client %s", p.ClientID)
		h.store.Save(&models.Notification{
			ID:           uuid.New().String(),
			Channel:      "SMS",
			Recipient:    "+79000000000", // мок
			TemplateCode: "PUPPY_RESERVED",
			Status:       "SENT",
			CreatedAt:    time.Now().UTC(),
			ClientID:     p.ClientID,
		})

	case events.EventTypePuppyExpired:
		var p events.PuppyExpiredPayload
		if err := events.DecodePayload(env, &p); err != nil {
			return
		}
		log.Printf("[notification] puppy.expired -> send EMAIL for reservation %s", p.ReservationID)
		h.store.Save(&models.Notification{
			ID:           uuid.New().String(),
			Channel:      "EMAIL",
			Recipient:    "client@example.com",
			TemplateCode: "RESERVATION_CANCELLED",
			Status:       "SENT",
			CreatedAt:    time.Now().UTC(),
			ClientID:     "client-123",
		})
	}
}