package state

import (
	"errors"
	"example.com/go58/probe"
)

var ErrNotFound = errors.New("circuitprobe item not found")

func (s *Store) Update(id string, fn func(*probe.CircuitProbe) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
