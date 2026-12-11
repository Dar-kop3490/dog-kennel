package storage

import (
	"microservice/notification-service/models"
	"sync"
)

type Storage struct {
	mu   sync.RWMutex
	data map[string]*models.Notification
	// Индекс по клиенту
	byClient map[string][]string
}

func NewInMemory() *Storage {
	return &Storage{
		data:     make(map[string]*models.Notification),
		byClient: make(map[string][]string),
	}
}

func (s *Storage) Save(n *models.Notification) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[n.ID] = n
	if n.ClientID != "" {
		s.byClient[n.ClientID] = append(s.byClient[n.ClientID], n.ID)
	}
}

func (s *Storage) ListByClient(clientID string, page, size int) ([]*models.Notification, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byClient[clientID]
	var out []*models.Notification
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