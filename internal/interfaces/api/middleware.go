package api

import (
	"context"
	"net/http"
	"time"

	"jee-doubt-solver-backend/pkg/logger"

	"github.com/google/uuid"
)

// LoggingMiddleware wraps HTTP handlers with comprehensive logging
func LoggingMiddleware(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Generate unique request ID
			requestID := uuid.New().String()
			
			// Create context with request information
			ctx := context.WithValue(r.Context(), "request_id", requestID)
			ctx = context.WithValue(ctx, "request", r)
			
			// Log request start
			log.Info(ctx, "Request started",
				logger.String("method", r.Method),
				logger.String("path", r.URL.Path),
				logger.String("query", r.URL.RawQuery),
				logger.String("user_agent", r.UserAgent()),
				logger.String("ip", getClientIP(r)),
			)

			// Create response writer wrapper to capture status code
			wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			
			// Process request
			next.ServeHTTP(wrappedWriter, r.WithContext(ctx))
			
			// Calculate duration
			duration := time.Since(start)
			
			// Log request completion
			ctx = context.WithValue(ctx, "duration", duration)
			ctx = context.WithValue(ctx, "status", wrappedWriter.statusCode)
			
			if wrappedWriter.statusCode >= 400 {
				log.Error(ctx, "Request completed with error",
					logger.Int("status", wrappedWriter.statusCode),
					logger.String("duration", duration.String()),
				)
			} else {
				log.Info(ctx, "Request completed successfully",
					logger.Int("status", wrappedWriter.statusCode),
					logger.String("duration", duration.String()),
				)
			}
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check for forwarded headers first
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return r.RemoteAddr
} 