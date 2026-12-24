package store

import (
	"fmt"
	"sync"
)

// structure to handle KV store
type Store struct {
	/*
		Synchronization:
		A mutex is required to prevent simultaneous writes.
		Otherwise, reading operations can happen at the same time with others reading operations, but not with writing ones.
		For this purpose, I use RWMutex
	*/
	mu    *sync.RWMutex
	items map[string]any
}

func NewStore() *Store {
	return &Store{
		mu:    &sync.RWMutex{},
		items: make(map[string]any),
	}
}

// get an element from the store
func (s *Store) Get(key string) (any, error) {
	// lock mutex and perform the opration
	s.mu.RLock()
	defer s.mu.RUnlock() // this automatically call's the unlock before exiting the function
	val, ok := s.items[key]

	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, key)
	}

	return val, nil
}

// insert an element into the store
func (s *Store) Put(key string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = value
}

// delete an element from store, if it exists
func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[key]; !ok {
		// the key doesn't exist
		return fmt.Errorf("%w: %s", ErrNotFound, key)
	}

	delete(s.items, key)
	return nil
}
