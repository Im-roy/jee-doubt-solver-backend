package main

import (
	"context"
	"jee-doubt-solver-backend/pkg/logger"
)

// Example of using the logging system in different scenarios

func main() {
	// Initialize logger
	log := logger.NewFromEnv()

	// Example 1: Basic logging
	log.Info(context.Background(), "Application started")

	// Example 2: Logging with fields
	log.Info(context.Background(), "User action performed",
		logger.String("user_id", "12345"),
		logger.String("action", "login"),
		logger.String("ip", "192.168.1.100"),
	)

	// Example 3: Error logging with context
	log.Error(context.Background(), "Database connection failed",
		logger.String("error", "connection timeout"),
		logger.String("database", "postgres"),
		logger.String("host", "localhost:5432"),
	)

	// Example 4: Debug logging for development
	log.Debug(context.Background(), "Processing user request",
		logger.String("method", "POST"),
		logger.String("endpoint", "/api/v1/users"),
		logger.Any("request_body", map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
		}),
	)

	// Example 5: Warning logging
	log.Warn(context.Background(), "High memory usage detected",
		logger.Float("memory_usage_percent", 85.5),
		logger.String("threshold", "80%"),
	)

	// Example 6: Logging with request context
	ctx := context.WithValue(context.Background(), "request_id", "req-12345")
	ctx = context.WithValue(ctx, "user_id", "user-67890")

	log.Info(ctx, "Processing payment",
		logger.String("payment_id", "pay-abc123"),
		logger.Float("amount", 99.99),
		logger.String("currency", "USD"),
	)

	// Example 7: Conditional logging based on level
	if logLevel := getLogLevel(); logLevel == "DEBUG" {
		log.Debug(ctx, "Detailed operation information",
			logger.String("operation", "complex_calculation"),
			logger.Any("intermediate_results", []int{1, 2, 3, 4, 5}),
		)
	}

	// Example 8: Performance logging
	log.Info(ctx, "Operation completed",
		logger.String("operation", "data_processing"),
		logger.String("duration", "2.5s"),
		logger.Int("records_processed", 1000),
	)
}

// Helper function to get log level (simulated)
func getLogLevel() string {
	return "DEBUG"
}

// Example of logging in a service layer
type UserService struct {
	logger logger.Logger
}

func (s *UserService) CreateUser(ctx context.Context, user User) error {
	s.logger.Info(ctx, "Creating new user",
		logger.String("email", user.Email),
		logger.String("name", user.Name),
	)

	// Simulate some work
	if err := validateUser(user); err != nil {
		s.logger.Error(ctx, "User validation failed",
			logger.String("error", err.Error()),
			logger.String("email", user.Email),
		)
		return err
	}

	s.logger.Info(ctx, "User created successfully",
		logger.String("user_id", user.ID),
		logger.String("email", user.Email),
	)

	return nil
}

// Example of logging in a repository layer
type UserRepository struct {
	logger logger.Logger
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	r.logger.Debug(ctx, "Searching for user by email",
		logger.String("email", email),
	)

	// Simulate database query
	user, err := r.queryDatabase(ctx, email)
	if err != nil {
		r.logger.Error(ctx, "Database query failed",
			logger.String("error", err.Error()),
			logger.String("email", email),
			logger.String("query", "SELECT * FROM users WHERE email = ?"),
		)
		return nil, err
	}

	if user == nil {
		r.logger.Info(ctx, "User not found",
			logger.String("email", email),
		)
		return nil, nil
	}

	r.logger.Debug(ctx, "User found",
		logger.String("user_id", user.ID),
		logger.String("email", user.Email),
	)

	return user, nil
}

// Mock types for examples
type User struct {
	ID    string
	Name  string
	Email string
}

func validateUser(user User) error {
	// Mock validation
	return nil
}

func (r *UserRepository) queryDatabase(ctx context.Context, email string) (*User, error) {
	// Mock database query
	return &User{ID: "123", Name: "John Doe", Email: email}, nil
} 