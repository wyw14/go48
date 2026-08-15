package source

import (
	"sync"
	"example.com/go48/option"
)

type Store struct {
	mu sync.RWMutex
	items map[string]option.ConfigEntry
}

func New() *Store { return &Store{items: make(map[string]option.ConfigEntry)} }

func (s *Store) Save(e option.ConfigEntry) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (option.ConfigEntry, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
