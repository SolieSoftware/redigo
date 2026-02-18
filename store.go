package main

import "sync"

type Store struct {
	// Internal data structure to hold key-value pairs
	data map[string]string
	mu   sync.RWMutex
}

func newStore() *Store {
	return &Store{
		// Initialize the data map
		data: make(map[string]string),
		// No need to initialize the mutex, it will be zero-value initialized
	}
}

func (s *Store) Set(key, value string) {
	// Implementation to set the key-value pair in the store
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *Store) Get(key string) (string, bool) {
	// Implementation to get the value associated with the key from the store
	s.mu.RLock()
	defer s.mu.RUnlock()
	if value, exists := s.data[key]; exists {
		return value, true
	}
	return "", false
}

func (s *Store) Delete(key string) {
	// Implementation to delete the key-value pair from the store
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}