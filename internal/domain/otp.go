package domain

import "time"

// SignupSession holds the data for a pending signup verification.
type OTPSession struct {
	ID           string
	Purpose      string // "signup" or "login"
	Name         string // optional (only for signup)
	Email        string // optional (only for signup)
	MobileNumber string
	OTP          string
	CreatedAt    time.Time
	ExpiresAt    time.Time
}
