package storage

import (
	"microservice/payment-service/models"
	"sync"
)

type Storage struct {
	mu       sync.RWMutex
	payments map[string]*models.Payment
	// Индекс по idempotency key
	byKey map[string]string
}

func NewInMemory() *Storage {
	return &Storage{
		payments: make(map[string]*models.Payment),
		byKey:    make(map[string]string),
	}
}

func (s *Storage) FindByKey(key string) *models.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id, ok := s.byKey[key]; ok {
		if p, ok := s.payments[id]; ok {
			return p
		}
	}
	return nil
}

func (s *Storage) Save(p *models.Payment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.payments[p.ID] = p
	if p.IdempotencyKey != "" {
		s.byKey[p.IdempotencyKey] = p.ID
	}
}

func (s *Storage) Get(id string) *models.Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.payments[id]; ok {
		cp := *p
		return &cp
	}
	return nil
}

func (s *Storage) UpdateStatus(id, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok {
		return false
	}
	p.Status = status
	return true
}