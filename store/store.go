package store

import "fmt"

// structure to handle KV store
type Store struct {
	items map[string]any
}

func NewStore() *Store {
	return &Store{
		items: make(map[string]any),
	}
}

func (s Store) Get(key string) (any, error) {
	val, ok := s.items[key]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, key)
	}

	return val, nil
}

func (s Store) Put(key string, value any) {
	s.items[key] = value
}

func (s Store) Delete(key string) bool {
	_, ok := s.items[key]
	if !ok {
		// the key doesn't exist
		return false
	}

	delete(s.items, key)
	return true
}
