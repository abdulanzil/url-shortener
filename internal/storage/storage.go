// Package storage defines the persistence contract for short links and
// provides a thread-safe in-memory implementation.
package storage

import (
	"errors"
	"sync"
	"time"
)

// ErrNotFound is returned when a short code does not exist in the store.
var ErrNotFound = errors.New("short code not found")

// ErrCodeTaken is returned when attempting to save a code that already exists.
var ErrCodeTaken = errors.New("short code already taken")

// Link is a stored mapping between a short code and its original URL.
type Link struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	Clicks    int64     `json:"clicks"`
}

// Store is the persistence contract; swap the implementation for Redis or
// Postgres without touching handlers.
type Store interface {
	// Save persists a new link. Returns ErrCodeTaken on code collision.
	Save(link Link) error
	// Get returns the link for a code. Returns ErrNotFound if absent.
	Get(code string) (Link, error)
	// IncrementClicks atomically bumps the click counter for a code.
	IncrementClicks(code string) error
}

// MemoryStore is an in-memory Store guarded by a read-write mutex.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]Link
}

// NewMemoryStore returns an empty, ready-to-use MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]Link)}
}

// Save persists the link unless its code is already taken.
func (s *MemoryStore) Save(link Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.links[link.Code]; exists {
		return ErrCodeTaken
	}
	s.links[link.Code] = link
	return nil
}

// Get returns the link for the given code.
func (s *MemoryStore) Get(code string) (Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, exists := s.links[code]
	if !exists {
		return Link{}, ErrNotFound
	}
	return link, nil
}

// IncrementClicks bumps the click counter for the given code.
func (s *MemoryStore) IncrementClicks(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, exists := s.links[code]
	if !exists {
		return ErrNotFound
	}
	link.Clicks++
	s.links[code] = link
	return nil
}
