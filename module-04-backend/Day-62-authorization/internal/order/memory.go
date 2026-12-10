package order

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("order not found")
var ErrAlreadyAssigned = errors.New("order already has a courier")
var ErrInvalidCourier = errors.New("courier ID must be provided")

type Filter struct {
	UserID       string
	CourierID    string
	RestaurantID string
}

type Store interface {
	Create(o *Order) error
	ByID(id string) (Order, error)
	UpdateStatus(id string, status Status) (Order, error)
	List(filter Filter) ([]Order, int, error)
	AssignCourier(id, courierID string) (Order, error)
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func (m *MemoryStore) AssignCourier(
	id string,
	courierID string,
) (Order, error) {
	if courierID == "" {
		return Order{}, ErrInvalidCourier
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	o, exists := m.orders[id]
	if !exists {
		return Order{}, ErrNotFound
	}

	if o.CourierID != "" {
		return Order{}, ErrAlreadyAssigned
	}

	o.CourierID = courierID
	m.orders[id] = o

	return o, nil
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

func validTransition(current, next Status) bool {
	switch current {
	case StatusPlaced:
		return next == StatusAccepted ||
			next == StatusRejected ||
			next == StatusCancelled

	case StatusAccepted:
		return next == StatusCooking

	case StatusCooking:
		return next == StatusOnTheWay

	case StatusOnTheWay:
		return next == StatusDelivered

	default:
		return false
	}
}

func (m *MemoryStore) UpdateStatus(id string, newStatus Status) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	o, exists := m.orders[id]
	if !exists {
		return Order{}, ErrNotFound
	}

	if !validTransition(o.Status, newStatus) {
		return Order{}, ErrInvalidTransition
	}

	o.Status = newStatus
	m.orders[id] = o

	return o, nil
}

func (m *MemoryStore) List(filter Filter) ([]Order, int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	orders := make([]Order, 0)

	for _, o := range m.orders {
		if filter.UserID != "" && o.UserID != filter.UserID {
			continue
		}

		if filter.CourierID != "" && o.CourierID != filter.CourierID {
			continue
		}

		if filter.RestaurantID != "" && o.RestaurantID != filter.RestaurantID {
			continue
		}

		orders = append(orders, o)
	}

	return orders, len(orders), nil
}
