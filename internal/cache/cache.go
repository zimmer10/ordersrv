package cache

import (
	"sync"
	"sync/atomic"

	"github.com/zimmer10/ordersrv/internal/model"
)

// Store представляет in-memory кэш заказов
type Store struct {
	mu    sync.RWMutex
	items map[string]*model.Order
	hits   atomic.Int64
	misses atomic.Int64
	sets   atomic.Int64
}

// Stats содержит снимок статистики использования кэша
type Stats struct {
	Hits   int64 `json:"hits"`
	Misses int64 `json:"misses"`
	Sets   int64 `json:"sets"`
}

func New() *Store {
	return &Store{
		items: make(map[string]*model.Order),
	}
}

// Get возвращает заказ по ID и флаг наличия
func (s *Store) Get(id string) (*model.Order, bool) {
	s.mu.RLock()
	item, exists := s.items[id]
	s.mu.RUnlock()

	if exists {
		s.hits.Add(1)
	} else {
		s.misses.Add(1)
	}
	return item, exists
}

// Set сохраняет заказ в кэше
func (s *Store) Set(order *model.Order) {
	if order == nil || order.OrderUID == "" {
		return
	}

	s.mu.Lock()
	s.items[order.OrderUID] = order
	s.mu.Unlock()

	s.sets.Add(1)
}

// Warm заполняет кэш списком заказов
func (s *Store) Warm(orders []*model.Order) {
	var added int64

	s.mu.Lock()
	for _, order := range orders {
		if order != nil && order.OrderUID != "" {
			s.items[order.OrderUID] = order
			added++
		}
	}
	s.mu.Unlock()

	if added > 0 {
		s.sets.Add(added)
	}
}

// Len возвращает количество элементов в кэше
func (s *Store) Len() int {
	s.mu.RLock()
	n := len(s.items)
	s.mu.RUnlock()
	return n
}

// Stats возвращает текущую статистику кэша 
func (s *Store) Stats() Stats {
	return Stats{
		Hits:   s.hits.Load(),
		Misses: s.misses.Load(),
		Sets:   s.sets.Load(),
	}
}

// ResetStats сбрасывает статистику (для тестирования)
func (s *Store) ResetStats() {
	s.hits.Store(0)
	s.misses.Store(0)
	s.sets.Store(0)
}

// Keys возвращает список всех ключей в кэше (для отладки)
func (s *Store) Keys() []string {
	s.mu.RLock()
	keys := make([]string, 0, len(s.items))
	for k := range s.items {
		keys = append(keys, k)
	}
	s.mu.RUnlock()
	return keys
}

// Clear очищает кэш (для тестирования)
func (s *Store) Clear() {
	s.mu.Lock()
	s.items = make(map[string]*model.Order)
	s.mu.Unlock()
	s.ResetStats()
}
