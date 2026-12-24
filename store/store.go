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

// get an element from the store
func (s Store) Get(key string) (any, error) {
	val, ok := s.items[key]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, key)
	}

	return val, nil
}

// insert an element into the store
func (s Store) Put(key string, value any) {
	s.items[key] = value
}

// delete an element from store, if it exists
func (s Store) Delete(key string) error {
	_, ok := s.items[key]
	if !ok {
		// the key doesn't exist
		return fmt.Errorf("%w: %s", ErrNotFound, key)
	}

	delete(s.items, key)
	return nil
}
