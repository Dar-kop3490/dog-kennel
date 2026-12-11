package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"microservice/catalog-service/models"
	"microservice/catalog-service/storage"
	apperr "microservice/common/errors"

	"github.com/gorilla/mux"
)

type Handler struct {
	store *storage.Storage
}

func New(store *storage.Storage) *Handler {
	return &Handler{store: store}
}

func (h *Handler) GetPuppies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	breed := q.Get("breed")
	status := q.Get("status")

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 0 {
		page = 0
	}
	size, _ := strconv.Atoi(q.Get("size"))
	if size < 1 || size > 100 {
		size = 20
	}

	result := h.store.List(breed, status, page, size)
	w.Header().Set("Content-Type", "application/json")
	httpJSON(w, http.StatusOK, result)
}

func (h *Handler) GetPuppyByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p := h.store.Get(id)
	if p == nil {
		apperr.NotFound(w, "Puppy not found")
		return
	}
	httpJSON(w, http.StatusOK, p)
}

func (h *Handler) GetInternalPuppyByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p := h.store.Get(id)
	if p == nil {
		apperr.NotFound(w, "Puppy not found")
		return
	}
	httpJSON(w, http.StatusOK, models.PuppyInternal{
		ID:     p.ID,
		Status: p.Status,
		Price:  p.Price,
	})
}

func (h *Handler) PatchInternalPuppyStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		apperr.BadRequest(w, "Invalid request body")
		return
	}
	if req.Status != "AVAILABLE" && req.Status != "RESERVED" && req.Status != "SOLD" {
		apperr.BadRequest(w, "Invalid status value")
		return
	}

	if err := h.store.UpdateStatus(id, req.Status); err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			apperr.NotFound(w, "Puppy not found")
		case errors.Is(err, storage.ErrInvalidTransition):
			apperr.Conflict(w, "Invalid status transition")
		default:
			apperr.Internal(w, err.Error())
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}