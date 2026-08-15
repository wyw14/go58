package state

import (
	"sync"
	"example.com/go58/probe"
)

type Store struct {
	mu sync.RWMutex
	items map[string]probe.CircuitProbe
}

func New() *Store { return &Store{items: make(map[string]probe.CircuitProbe)} }

func (s *Store) Save(e probe.CircuitProbe) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (probe.CircuitProbe, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
