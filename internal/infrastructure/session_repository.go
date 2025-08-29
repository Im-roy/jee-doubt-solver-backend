package infrastructure

import (
	"context"
	"fmt"
	"sync"
)

type InMemorySessionRepo struct {
	sessions map[string]string
	mu       sync.RWMutex
}

func NewInMemorySessionRepo() *InMemorySessionRepo {
	return &InMemorySessionRepo{
		sessions: make(map[string]string),
	}
}

func (r *InMemorySessionRepo) Save(ctx context.Context, userID string, sessionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[userID] = sessionID
	return nil
}

func (r *InMemorySessionRepo) FindByUserID(ctx context.Context, userID string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sessionID, ok := r.sessions[userID]
	if !ok {
		return "", fmt.Errorf("session not found")
	}
	return sessionID, nil
}

func (r *InMemorySessionRepo) Delete(ctx context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, userID)
	return nil
}
