package handlers

import (
	"bytes"
	"encoding/json"
	"microservice/catalog-service/storage"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func setupRouter(h *Handler) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/puppies", h.GetPuppies).Methods("GET")
	r.HandleFunc("/api/v1/puppies/{id}", h.GetPuppyByID).Methods("GET")
	r.HandleFunc("/internal/v1/puppies/{id}", h.GetInternalPuppyByID).Methods("GET")
	r.HandleFunc("/internal/v1/puppies/{id}/status", h.PatchInternalPuppyStatus).Methods("PATCH")
	return r
}

func TestGetPuppies_Returns200(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)
	router := setupRouter(h)

	req := httptest.NewRequest("GET", "/api/v1/puppies?status=AVAILABLE", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rr.Code)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
		t.Fatalf("ошибка декодирования: %v", err)
	}

	total := int(result["totalElements"].(float64))
	if total != 2 {
		t.Errorf("ожидалось 2 щенка, получено %d", total)
	}
}

func TestGetPuppyByID_NotFound_Returns404(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)
	router := setupRouter(h)

	req := httptest.NewRequest("GET", "/api/v1/puppies/non-existent", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус 404, получен %d", rr.Code)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/problem+json" {
		t.Errorf("ожидался Content-Type application/problem+json, получен %s", contentType)
	}

	var problem map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&problem)
	if int(problem["status"].(float64)) != 404 {
		t.Errorf("ожидался status 404 в теле, получен %v", problem["status"])
	}
}

func TestPatchStatus_ValidTransition_Returns200(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)
	router := setupRouter(h)

	body := bytes.NewBufferString(`{"status":"RESERVED"}`)
	req := httptest.NewRequest("PATCH", "/internal/v1/puppies/1/status", body)
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d. Body: %s", rr.Code, rr.Body.String())
	}
}

func TestPatchStatus_InvalidTransition_Returns409(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)
	router := setupRouter(h)

	// Переводим щенка в SOLD
	store.UpdateStatus("1", "RESERVED")
	store.UpdateStatus("1", "SOLD")

	body := bytes.NewBufferString(`{"status":"AVAILABLE"}`)
	req := httptest.NewRequest("PATCH", "/internal/v1/puppies/1/status", body)
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("ожидался статус 409, получен %d", rr.Code)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/problem+json" {
		t.Errorf("ожидался Content-Type application/problem+json, получен %s", contentType)
	}
}

func TestGetInternalPuppyByID_ReturnsOnlyRequiredFields(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)
	router := setupRouter(h)

	req := httptest.NewRequest("GET", "/internal/v1/puppies/123e4567-e89b-12d3-a456-426614174000", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "123e4567-e89b-12d3-a456-426614174000"})
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", rr.Code)
	}

	var result map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&result)

	// Должны быть только id, status, price
	if _, ok := result["id"]; !ok {
		t.Error("отсутствует поле id")
	}
	if _, ok := result["status"]; !ok {
		t.Error("отсутствует поле status")
	}
	if _, ok := result["price"]; !ok {
		t.Error("отсутствует поле price")
	}
	// Breed НЕ должно быть во внутреннем API
	if _, ok := result["breed"]; ok {
		t.Error("поле breed не должно присутствовать во внутреннем API")
	}
}