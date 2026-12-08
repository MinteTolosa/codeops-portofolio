package order

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("order not found")

type Store interface {
	Create(o *Order) error
	ByID(id string) (Order, error)
	UpdateStatus(id string, status Status) (Order, error)
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]Order),
	}
}

func (m *MemoryStore) Create(o *Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.orders[o.ID] = *o
	return nil
}

func (m *MemoryStore) ByID(id string) (Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	o, exists := m.orders[id]
	if !exists {
		return Order{}, ErrNotFound
	}

	return o, nil
}

func (m *MemoryStore) UpdateStatus(id string, newStatus Status) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	o, exists := m.orders[id]
	if !exists {
		return Order{}, ErrNotFound
	}

	if newStatus != o.Status+1 {
		return Order{}, ErrInvalidTransition
	}

	o.Status = newStatus
	m.orders[id] = o

	return o, nil
}
