package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"jee-doubt-solver-backend/internal/application"
	"jee-doubt-solver-backend/pkg/logger"
)

type AuthHandler struct {
	authService *application.AuthService
	logger      logger.Logger
}

func NewAuthHandler(authService *application.AuthService, logger logger.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: logger}
}

// DRY helper function to write JSON responses
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// DRY helper function for error responses
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

type signupInitiateRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	MobileNumber string `json:"mobile_number"`
}

func (h *AuthHandler) signupInitiate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "Signup initiation started",
		logger.String("endpoint", "/api/v1/auth/signup-initiate"),
	)
	
	var req signupInitiateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(ctx, "Failed to decode signup request body",
			logger.String("error", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	h.logger.Info(ctx, "Processing signup request",
		logger.String("email", req.Email),
		logger.String("mobile", req.MobileNumber),
		logger.String("name", req.Name),
	)

	otpID, err := h.authService.SignupInitiate(ctx, req.Name, req.Email, req.MobileNumber)
	if err != nil {
		h.logger.Error(ctx, "Failed to initiate signup",
			logger.String("error", err.Error()),
			logger.String("email", req.Email),
			logger.String("mobile", req.MobileNumber),
		)
		writeError(w, http.StatusInternalServerError, "failed to initiate signup"+err.Error())
		return
	}

	h.logger.Info(ctx, "Signup initiation successful",
		logger.String("otp_id", otpID),
		logger.String("email", req.Email),
		logger.String("mobile", req.MobileNumber),
	)

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "OTP sent to mobile",
		"otp_id":  otpID,
	})
}

type loginRequest struct {
	MobileNumber string `json:"mobile_number"`
}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "Login initiation started",
		logger.String("endpoint", "/api/v1/auth/login"),
	)
	
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MobileNumber == "" {
		h.logger.Error(ctx, "Failed to decode login request body",
			logger.String("error", err.Error()),
			logger.String("mobile", req.MobileNumber),
		)
		writeError(w, http.StatusBadRequest, "invalid mobile number")
		return
	}

	h.logger.Info(ctx, "Processing login request",
		logger.String("mobile", req.MobileNumber),
	)

	sessionID, err := h.authService.InitiateLogin(ctx, req.MobileNumber)
	if err != nil {
		h.logger.Error(ctx, "Failed to initiate login",
			logger.String("error", err.Error()),
			logger.String("mobile", req.MobileNumber),
		)
		writeError(w, http.StatusInternalServerError, "failed to initiate login")
		return
	}

	h.logger.Info(ctx, "Login initiation successful",
		logger.String("session_id", sessionID),
		logger.String("mobile", req.MobileNumber),
	)

	writeJSON(w, http.StatusOK, map[string]string{
		"message":    "OTP sent to mobile",
		"session_id": sessionID,
	})
}

type verifyOTPRequest struct {
	SessionID string `json:"session_id"`
	OTP       string `json:"otp"`
}

func (h *AuthHandler) verifyOTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "OTP verification started",
		logger.String("endpoint", "/api/v1/auth/verify-otp"),
	)
	
	var req verifyOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error(ctx, "Failed to decode OTP verification request body",
			logger.String("error", err.Error()),
		)
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	h.logger.Info(ctx, "Processing OTP verification request",
		logger.String("session_id", req.SessionID),
		logger.String("otp_length", fmt.Sprintf("%d", len(req.OTP))),
	)

	token, user, err := h.authService.VerifyOTP(ctx, req.SessionID, req.OTP)
	if err != nil {
		h.logger.Error(ctx, "OTP verification failed",
			logger.String("error", err.Error()),
			logger.String("session_id", req.SessionID),
		)
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	h.logger.Info(ctx, "OTP verification successful",
		logger.String("session_id", req.SessionID),
		logger.String("user_id", user.ID),
		logger.String("user_email", user.Email),
	)

	writeJSON(w, http.StatusOK, map[string]any{
		"message":      "login successful",
		"access_token": token,
		"user":         user,
	})
}
