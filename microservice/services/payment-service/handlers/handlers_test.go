package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"microservice/payment-service/storage"
)

func TestCreatePayment_WithoutIdempotencyKey_Returns400(t *testing.T) {
	store := storage.NewInMemory()
	h := &Handler{store: store}

	body := bytes.NewBufferString(`{"amount":100,"currency":"RUB","description":"test"}`)
	req := httptest.NewRequest("POST", "/internal/v1/payments", body)
	rr := httptest.NewRecorder()

	h.CreatePayment(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestCreatePayment_Idempotent_ReturnsSameID(t *testing.T) {
	store := storage.NewInMemory()
	h := &Handler{store: store}

	body := bytes.NewBufferString(`{"amount":100,"currency":"RUB","description":"test"}`)
	req1 := httptest.NewRequest("POST", "/internal/v1/payments", body)
	req1.Header.Set("Idempotency-Key", "key-123")
	rr1 := httptest.NewRecorder()
	h.CreatePayment(rr1, req1)

	var p1 map[string]interface{}
	_=json.NewDecoder(rr1.Body).Decode(&p1)

	// Повторный запрос
	body2 := bytes.NewBufferString(`{"amount":100,"currency":"RUB","description":"test"}`)
	req2 := httptest.NewRequest("POST", "/internal/v1/payments", body2)
	req2.Header.Set("Idempotency-Key", "key-123")
	rr2 := httptest.NewRecorder()
	h.CreatePayment(rr2, req2)

	var p2 map[string]interface{}
	_=json.NewDecoder(rr2.Body).Decode(&p2)

	if p1["id"] != p2["id"] {
		t.Errorf("idempotency failed: %v != %v", p1["id"], p2["id"])
	}
}