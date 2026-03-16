package store

import (
	"sync"

	"github.com/gustavo-olmedo/go-async-email-notification-service/internal/models"
)

type MemoryStore struct {
	mu     sync.RWMutex
	users  map[string]models.User
	orders map[string]models.Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:  make(map[string]models.User),
		orders: make(map[string]models.Order),
	}
}

func (s *MemoryStore) SaveUser(user models.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[user.ID] = user
}

func (s *MemoryStore) SaveOrder(order models.Order) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders[order.ID] = order
}