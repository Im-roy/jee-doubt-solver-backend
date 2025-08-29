package domain

import "context"

// UserRepository is an interface for interacting with user data.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByPhone(ctx context.Context, phone string) (*User, error)
}

// OTPRepository is an interface for interacting with OTP data.
type OTPRepository interface {
	Save(ctx context.Context, session *OTPSession) error
	FindByID(ctx context.Context, id string) (*OTPSession, error)
	Delete(ctx context.Context, id string) error
}

type OTPSessionRepository interface {
	Save(ctx context.Context, session *OTPSession) error
	FindByID(ctx context.Context, id string) (*OTPSession, error)
}

type SessionRepository interface {
	Save(ctx context.Context, userID string, sessionID string) error
	FindByUserID(ctx context.Context, userID string) (string, error)
	Delete(ctx context.Context, userID string) error
}
