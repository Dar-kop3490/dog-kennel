package storage

import (
	"microservice/catalog-service/models"
	"sync"
)

type Storage struct {
	mu      sync.RWMutex
	puppies map[string]*models.Puppy
}

func NewInMemory() *Storage {
	s := &Storage{puppies: make(map[string]*models.Puppy)}
	// Демо-данные
	s.puppies["1"] = &models.Puppy{
		ID:       "1",
		Breed:    "Корги",
		LitterID: "1",
		Status:   "AVAILABLE",
		Price:    50000,
		PhotoURL: "https://minio.example.com/puppies/123e.jpg",
	}
	s.puppies["2"] = &models.Puppy{
		ID:       "2",
		Breed:    "Лабрадор",
		LitterID: "2",
		Status:   "AVAILABLE",
		Price:    70000,
		PhotoURL: "https://minio.example.com/puppies/223e.jpg",
	}
	return s
}

func (s *Storage) List(breed, status string, page, size int) *models.PuppyPage {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var filtered []models.Puppy
	for _, p := range s.puppies {
		if breed != "" && p.Breed != breed {
			continue
		}
		if status != "" && p.Status != status {
			continue
		}
		filtered = append(filtered, *p)
	}

	total := len(filtered)
	start := page * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	totalPages := (total + size - 1) / size

	return &models.PuppyPage{
		Content:       filtered[start:end],
		Page:          page,
		Size:          size,
		TotalElements: total,
		TotalPages:    totalPages,
	}
}

func (s *Storage) Get(id string) *models.Puppy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.puppies[id]; ok {
		cp := *p
		return &cp
	}
	return nil
}

// UpdateStatus возвращает ошибку, если переход недопустим
func (s *Storage) UpdateStatus(id, newStatus string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.puppies[id]
	if !ok {
		return ErrNotFound
	}
	if !validTransition(p.Status, newStatus) {
		return ErrInvalidTransition
	}
	p.Status = newStatus
	return nil
}

var (
	ErrNotFound          = &StorageError{"not_found"}
	ErrInvalidTransition = &StorageError{"invalid_transition"}
)

type StorageError struct{ Code string }

func (e *StorageError) Error() string { return e.Code }

func validTransition(from, to string) bool {
	m := map[string][]string{
		"AVAILABLE": {"RESERVED", "SOLD"},
		"RESERVED":  {"SOLD", "AVAILABLE"},
	}
	for _, allowed := range m[from] {
		if allowed == to {
			return true
		}
	}
	return false
}