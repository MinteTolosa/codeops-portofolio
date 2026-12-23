package user

import (
	"errors"
	"sync"
)

var ErrUserNotFound = errors.New("user not found")

type Store struct {
	mu      sync.RWMutex
	users   map[string]User
	byPhone map[Phone]string
}

func NewStore(seedUsers []User) *Store {
	store := &Store{
		users:   make(map[string]User),
		byPhone: make(map[Phone]string),
	}

	for _, u := range seedUsers {
		store.users[u.ID] = u
		store.byPhone[u.Phone] = u.ID
	}

	return store
}

func (s *Store) ByPhone(phone Phone) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, exists := s.byPhone[phone]
	if !exists {
		return User{}, ErrUserNotFound
	}

	u, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}

	return u, nil
}

func (s *Store) ByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}

	return u, nil
}
