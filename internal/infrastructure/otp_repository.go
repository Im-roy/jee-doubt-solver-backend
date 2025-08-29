package infrastructure

import (
	"context"
	"errors"
	"jee-doubt-solver-backend/internal/domain"
	"sync"
)

type OTPRepository struct {
	data map[string]*domain.OTPSession
	mu   sync.RWMutex
}

func NewOTPRepository() *OTPRepository {
	return &OTPRepository{
		data: make(map[string]*domain.OTPSession),
	}
}

func (r *OTPRepository) Save(ctx context.Context, session *domain.OTPSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[session.ID] = session
	return nil
}

func (r *OTPRepository) FindByID(ctx context.Context, id string) (*domain.OTPSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.data[id]
	if !ok {
		return nil, errors.New("otp session not found")
	}
	return s, nil
}

func (r *OTPRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}
