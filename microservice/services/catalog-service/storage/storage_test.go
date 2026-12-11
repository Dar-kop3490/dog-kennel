package storage

import (
	"testing"
)

// TestUpdateStatus_InvalidTransition проверяет ключевое бизнес-правило:
// нельзя перевести проданного щенка обратно в AVAILABLE.
// Это защищает от логических ошибок и нарушений целостности данных.
func TestUpdateStatus_InvalidTransition(t *testing.T) {
	store := NewInMemory()
	puppyID := "1"

	// Сценарий: щенок успешно продаётся (AVAILABLE → RESERVED → SOLD)
	if err := store.UpdateStatus(puppyID, "RESERVED"); err != nil {
		t.Fatalf("переход AVAILABLE → RESERVED должен быть разрешён: %v", err)
	}
	if err := store.UpdateStatus(puppyID, "SOLD"); err != nil {
		t.Fatalf("переход RESERVED → SOLD должен быть разрешён: %v", err)
	}

	// Попытка нарушить бизнес-правило: вернуть проданного щенка в каталог
	err := store.UpdateStatus(puppyID, "AVAILABLE")

	// Ожидаем: отказ с ошибкой ErrInvalidTransition
	if err != ErrInvalidTransition {
		t.Errorf("ожидалась ошибка ErrInvalidTransition, получена: %v", err)
	}

	// Проверяем, что статус НЕ изменился (остался SOLD)
	p := store.Get(puppyID)
	if p.Status != "SOLD" {
		t.Errorf("статус не должен был измениться, ожидался SOLD, получен %s", p.Status)
	}
}