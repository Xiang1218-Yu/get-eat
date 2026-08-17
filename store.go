package main

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

// Store is a thread-safe, JSON-file-backed store for the whole DB.
// All reads/writes go through the store so the on-disk file is the source of truth.
type Store struct {
	mu   sync.RWMutex
	path string
	db   DB
}

// NewStore loads the DB from path, creating an empty file if none exists.
func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, s.save() // create empty file
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s.db); err != nil {
		return nil, err
	}
	return s, nil
}

// save writes the DB to disk. Caller must hold s.mu (or call from a locked context).
func (s *Store) save() error {
	data, err := json.MarshalIndent(s.db, "", "  ")
	if err != nil {
		return err
	}
	// Write to a temp file then rename for atomicity.
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// withWrite runs fn under a write lock and persists on success.
func (s *Store) withWrite(fn func(db *DB) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.db); err != nil {
		return err
	}
	return s.save()
}

// withCartWrite keeps a cart mutation and its persistence in the same critical
// section. Returning the committed cart prevents handlers from assembling a
// response from an unlocked snapshot.
func (s *Store) withCartWrite(fn func(db *DB) (Cart, error)) (Cart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart, err := fn(&s.db)
	if err != nil {
		return Cart{}, err
	}
	if err := s.save(); err != nil {
		return Cart{}, err
	}
	return cart, nil
}

// withRead runs fn under a read lock.
func (s *Store) withRead(fn func(db *DB)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&s.db)
}

// snapshot returns a deep-ish copy of the DB for read operations outside the lock.
func (s *Store) snapshot() DB {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db // slices point at same backing arrays; readers must not mutate.
}
