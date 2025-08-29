package application

import (
	"context"
	"crypto/rand"
	"fmt"
	"jee-doubt-solver-backend/internal/domain"
	"math/big"
	"time"

	"github.com/google/uuid"
)

// AuthService provides authentication-related services.
type AuthService struct {
	userRepo     domain.UserRepository
	otpRepo      domain.OTPRepository
	sessionRepo  domain.SessionRepository
	tokenManager TokenManager
}

// NewAuthService creates a new AuthService.
func NewAuthService(userRepo domain.UserRepository, otpRepo domain.OTPRepository,
	sessionRepo domain.SessionRepository) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		otpRepo:      otpRepo,
		sessionRepo:  sessionRepo,
		tokenManager: NewJWTManager("my-secret-key"),
	}
}

// SignupInitiate initiates the signup process by generating and storing an OTP.
func (s *AuthService) SignupInitiate(ctx context.Context, name, email, mobileNumber string) (string, error) {
	// 1. Validate input (simplified)
	if name == "" || email == "" || mobileNumber == "" {
		return "", fmt.Errorf("name, email, and mobile number are required")
	}

	// 2. Check if phone number already exists
	if _, err := s.userRepo.GetByPhone(ctx, mobileNumber); err == nil {
		return "", fmt.Errorf("mobile number already registered")
	}

	// 3. Generate OTP (e.g., 6-digit numeric)
	otp, err := generateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	// 4. Create signup session
	session := &domain.OTPSession{
		ID:           uuid.New().String(),
		Purpose:      "signup",
		OTP:          otp,
		Name:         name,
		Email:        email,
		MobileNumber: mobileNumber,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(5 * time.Minute), // OTP expiry
	}

	// 5. Store session (e.g., in Redis or DB)
	if err := s.otpRepo.Save(ctx, session); err != nil {
		return "", fmt.Errorf("failed to save signup session: %w", err)
	}

	// 6. Send OTP (to be implemented via SMS gateway)
	// NOTE: Use a proper SMS provider like Twilio, MSG91, etc.
	fmt.Printf("OTP for %s is %s\n", mobileNumber, otp) // For development/demo only

	return session.ID, nil
}

func generateOTP() (string, error) {
	return "123456", nil
	const digits = "0123456789"
	otp := make([]rune, 6) // use rune for safe string assembly

	for i := range otp {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", fmt.Errorf("random generation failed: %w", err)
		}
		otp[i] = rune(digits[n.Int64()])
	}

	return string(otp), nil
}

func (s *AuthService) VerifyOTP(ctx context.Context, sessionID, otp string) (string, *domain.User, error) {
	session, err := s.otpRepo.FindByID(ctx, sessionID)
	if err != nil {
		return "", nil, fmt.Errorf("invalid session")
	}

	if session.OTP != otp {
		return "", nil, fmt.Errorf("invalid OTP")
	}

	if time.Now().After(session.ExpiresAt) {
		return "", nil, fmt.Errorf("OTP expired")
	}

	var user *domain.User

	switch session.Purpose {
	case "signup":
		// Check if user already exists
		if _, err := s.userRepo.GetByPhone(ctx, session.MobileNumber); err == nil {
			return "", nil, fmt.Errorf("user already exists")
		}

		// Create new user
		user = &domain.User{
			ID:           uuid.NewString(),
			Name:         session.Name,
			Email:        session.Email,
			MobileNumber: session.MobileNumber,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return "", nil, fmt.Errorf("failed to create user: %w", err)
		}

	case "login":
		// Find existing user
		user, err = s.userRepo.GetByPhone(ctx, session.MobileNumber)
		if err != nil {
			return "", nil, fmt.Errorf("user not found")
		}

	default:
		return "", nil, fmt.Errorf("invalid session purpose")
	}

	// Create session
	sessionID = uuid.NewString()
	if err := s.sessionRepo.Save(ctx, user.ID, sessionID); err != nil {
		return "", nil, fmt.Errorf("failed to store session: %w", err)
	}

	// Generate JWT
	token, err := s.tokenManager.GenerateJWT(user.ID, sessionID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Clean up OTP session
	_ = s.otpRepo.Delete(ctx, session.ID)

	return token, user, nil
}

func (s *AuthService) InitiateLogin(ctx context.Context, mobile string) (string, error) {
	otp, err := generateOTP()
	if err != nil {
		return "", err
	}

	sessionID := uuid.NewString()
	otpSession := &domain.OTPSession{
		ID:           sessionID,
		MobileNumber: mobile,
		OTP:          otp,
		Purpose:      "login",
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(5 * time.Minute),
	}

	if err := s.otpRepo.Save(ctx, otpSession); err != nil {
		return "", err
	}

	fmt.Printf("OTP for %s is %s\n", mobile, otp) // log only for dev
	return sessionID, nil
}
