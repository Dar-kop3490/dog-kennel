package storage

import (
	"microservice/payment-service/models"
	"testing"
	"time"
)

// TestIdempotency_ReturnsSamePayment проверяет ключевое требование
// для платёжных систем: повторный запрос с тем же Idempotency-Key
// должен вернуть уже созданный платёж, а не создать дубликат.
// Это защищает от двойного списания средств при сетевых сбоях.
func TestIdempotency_ReturnsSamePayment(t *testing.T) {
	store := NewInMemory()

	// Первый запрос: создаём платёж с уникальным ключом идемпотентности
	payment := &models.Payment{
		ID:             "pay-001",
		Status:         "PENDING",
		Amount:         50000,
		Currency:       "RUB",
		CreatedAt:      time.Now(),
		IdempotencyKey: "idem-key-abc-123",
	}
	store.Save(payment)

	// Имитируем повторный запрос с тем же ключом
	found := store.FindByKey("idem-key-abc-123")

	// Проверка 1: платёж должен быть найден
	if found == nil {
		t.Fatal("платёж не найден по Idempotency-Key")
	}

	// Проверка 2: должен вернуться ТОТ ЖЕ платёж (не дубликат)
	if found.ID != "pay-001" {
		t.Errorf("ожидался ID pay-001, получен %s — нарушена идемпотентность", found.ID)
	}

	// Проверка 3: сумма не должна измениться
	if found.Amount != 50000 {
		t.Errorf("ожидалась сумма 50000, получена %v", found.Amount)
	}
}