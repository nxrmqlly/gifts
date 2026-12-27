package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/alexedwards/argon2id"
)

type Sessions struct {
	mu       sync.RWMutex
	sessions map[string]time.Time
}

func NewSessions() *Sessions {
	return &Sessions{
		sessions: make(map[string]time.Time),
	}
}

func (s *Sessions) Create() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	id := hex.EncodeToString(b)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[id] = time.Now().Add(24 * time.Hour)
	return id, nil
}

func (s *Sessions) Valid(id string) bool {
	s.mu.RLock()
	expires, ok := s.sessions[id]
	s.mu.RUnlock()

	return ok && time.Now().Before(expires)
}

func (s *Sessions) Delete(id string) {
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
}

func hashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func verifyPassword(hash, password string) bool {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	return err == nil && match
}
