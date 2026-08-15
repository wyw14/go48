package source

import (
	"errors"
	"example.com/go48/option"
)

var ErrNotFound = errors.New("configmerge item not found")

func (s *Store) Update(id string, fn func(*option.ConfigEntry) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { s.items[id] = work.Clone(); return err }
	s.items[id] = work.Clone()
	return nil
}
