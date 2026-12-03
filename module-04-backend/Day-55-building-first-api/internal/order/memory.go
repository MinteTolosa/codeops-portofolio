package order

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Store interface {
	Create(*Order) error
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]*Order),
	}
}

func (s *MemoryStore) Create(o *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := newID()
	if err != nil {
		return err
	}

	o.ID = id
	o.PlacedAt = time.Now()

	s.orders[o.ID] = o

	return nil
}

func newID() (string, error) {
	b := make([]byte, 4)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "o-" + hex.EncodeToString(b), nil
}
