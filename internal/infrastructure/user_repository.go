package infrastructure

import (
	"context"
	"errors"
	"sync"

	"jee-doubt-solver-backend/internal/domain"
)

type inMemoryUserRepository struct {
	users map[string]*domain.User
	mu    sync.RWMutex
}

func NewInMemoryUserRepository() domain.UserRepository {
	return &inMemoryUserRepository{
		users: make(map[string]*domain.User),
	}
}

func (r *inMemoryUserRepository) Create(ctx context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[user.MobileNumber]; ok {
		return errors.New("user with this phone number already exists")
	}

	r.users[user.MobileNumber] = user
	return nil
}

func (r *inMemoryUserRepository) GetByPhone(ctx context.Context, phone string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[phone]
	if !ok {
		return nil, errors.New("user not found")
	}

	return user, nil
}
