package main

import (
	"sync"
)

type entry struct {
	value string
	expiryAt time.Time
	hasTTL bool
}

type Store struct {
	// Internal data structure to hold key-value pairs
	data map[string]*entry
	mu   sync.RWMutex
}

func newStore() *Store {
	return &Store{
		// Initialize the data map
		data: make(map[string]*entry),
		// No need to initialize the mutex, it will be zero-value initialized
	}
}

func (s *Store) Set(key, value string) {
	// Implementation to set the key-value pair in the store
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = &entry{
		value: value,
	}
}

func (s *Store) Get(key string) (string, bool) {
    s.mu.RLock()
    entry, exists := s.data[key]
    s.mu.RUnlock()

    if !exists {
        return "", false
    }

    if entry.hasTTL && entry.expiresAt.Before(time.Now()) {
        s.mu.Lock()
        delete(s.data, key)
        s.mu.Unlock()
        return "", false
    }

    return entry.value, true
}

func (s *Store) Delete(key string) {
	// Implementation to delete the key-value pair from the store
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}