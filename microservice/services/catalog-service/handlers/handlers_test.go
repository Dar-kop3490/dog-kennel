package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"microservice/catalog-service/storage"

	"github.com/gorilla/mux"
)

func TestGetPuppies_ReturnsPage(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)

	req := httptest.NewRequest("GET", "/api/v1/puppies?status=AVAILABLE", nil)
	rr := httptest.NewRecorder()

	h.GetPuppies(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var result map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&result)
	if int(result["totalElements"].(float64)) != 2 {
		t.Errorf("expected 2 puppies, got %v", result["totalElements"])
	}
}

func TestPatchStatus_InvalidTransition_Returns409(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)

	// Щенок уже SOLD — нельзя перевести в AVAILABLE
	store.UpdateStatus("123e4567-e89b-12d3-a456-426614174000", "SOLD")

	body := bytes.NewBufferString(`{"status":"AVAILABLE"}`)
	req := httptest.NewRequest("PATCH", "/internal/v1/puppies/123e4567-e89b-12d3-a456-426614174000/status", body)
	req = mux.SetURLVars(req, map[string]string{"id": "123e4567-e89b-12d3-a456-426614174000"})
	rr := httptest.NewRecorder()

	h.PatchInternalPuppyStatus(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
}

func TestPatchStatus_ValidTransition_Returns200(t *testing.T) {
	store := storage.NewInMemory()
	h := New(store)

	body := bytes.NewBufferString(`{"status":"RESERVED"}`)
	req := httptest.NewRequest("PATCH", "/internal/v1/puppies/123e4567-e89b-12d3-a456-426614174000/status", body)
	req = mux.SetURLVars(req, map[string]string{"id": "123e4567-e89b-12d3-a456-426614174000"})
	rr := httptest.NewRecorder()

	h.PatchInternalPuppyStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}