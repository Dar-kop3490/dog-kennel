package idempotency

import (
	"sync"
)

// Store — in-memory хранилище идемпотентности
type Store struct {
	mu   sync.RWMutex
	keys map[string]bool
}

func NewStore() *Store {
	return &Store{keys: make(map[string]bool)}
}

// TryAcquire возвращает true, если ключ новый (захвачен)
func (s *Store) TryAcquire(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys[key] {
		return false
	}
	s.keys[key] = true
	return true
}

func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.keys[key]
}