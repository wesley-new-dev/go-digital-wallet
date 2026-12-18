package domain

import (
	"errors"
	"sync"
)

type IdempotencyStore struct {
	mu      sync.RWMutex
	entries map[string]string
}

func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{
		entries: make(map[string]string),
	}
}

func (s *IdempotencyStore) RegisterIfNew(key string, txID string) (alreadyExists bool, existingTxID string, err error) {
	if s == nil {
		return false, "", errors.New("idempotency store cannot be nil")
	}

	if key == "" {
		return false, "", errors.New("idempotency key cannot be empty")
	}

	if txID == "" {
		return false, "", errors.New("txID cannot be empty")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.entries == nil {
		s.entries = make(map[string]string)
	}

	if existing, ok := s.entries[key]; ok {
		return true, existing, nil
	}

	s.entries[key] = txID
	return false, txID, nil
}

func (s *IdempotencyStore) Get(key string) (string, bool) {
	if s == nil {
		return "", false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.entries == nil {
		return "", false
	}

	txID, ok := s.entries[key]
	return txID, ok
}
