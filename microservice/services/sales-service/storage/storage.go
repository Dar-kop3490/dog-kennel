package storage

import (
	"microservice/sales-service/models"
	"sync"
)

type Storage struct {
	mu   sync.RWMutex
	data map[string]*models.Reservation
	// Индексы
	byKey    map[string]string // idempotency key -> reservation id
	byClient map[string][]string
	// Обработчики событий (для идемпотентности)
	processedEvents map[string]bool
}

func NewInMemory() *Storage {
	return &Storage{
		data:            make(map[string]*models.Reservation),
		byKey:           make(map[string]string),
		byClient:        make(map[string][]string),
		processedEvents: make(map[string]bool),
	}
}

func (s *Storage) FindByKey(key string) *models.Reservation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id, ok := s.byKey[key]; ok {
		return s.data[id]
	}
	return nil
}

func (s *Storage) Save(r *models.Reservation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[r.ID] = r
	if r.IdempotencyKey != "" {
		s.byKey[r.IdempotencyKey] = r.ID
	}
	if r.ClientID != "" {
		s.byClient[r.ClientID] = append(s.byClient[r.ClientID], r.ID)
	}
}

func (s *Storage) Get(id string) *models.Reservation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r, ok := s.data[id]; ok {
		cp := *r
		return &cp
	}
	return nil
}

func (s *Storage) ListByClient(clientID string, page, size int) ([]*models.Reservation, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byClient[clientID]
	var out []*models.Reservation
	for _, id := range ids {
		out = append(out, s.data[id])
	}
	total := len(out)
	start := page * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return out[start:end], total
}

func (s *Storage) UpdateStatus(id, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[id]
	if !ok {
		return false
	}
	r.Status = status
	return true
}

func (s *Storage) IsEventProcessed(eventID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.processedEvents[eventID]
}

func (s *Storage) MarkEventProcessed(eventID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.processedEvents[eventID] = true
}