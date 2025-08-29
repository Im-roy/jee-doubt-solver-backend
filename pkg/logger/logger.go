package logger

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

var levelNames = map[LogLevel]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
}

// Logger interface for structured logging
type Logger interface {
	Debug(ctx context.Context, msg string, fields ...Field)
	Info(ctx context.Context, msg string, fields ...Field)
	Warn(ctx context.Context, msg string, fields ...Field)
	Error(ctx context.Context, msg string, fields ...Field)
}

// Field represents a key-value pair for structured logging
type Field struct {
	Key   string
	Value interface{}
}

// logger implements the Logger interface
type logger struct {
	level LogLevel
}

// New creates a new logger instance
func New(level LogLevel) Logger {
	return &logger{level: level}
}

// NewFromEnv creates a logger from environment variable LOG_LEVEL
func NewFromEnv() Logger {
	levelStr := os.Getenv("LOG_LEVEL")
	switch levelStr {
	case "DEBUG":
		return New(DEBUG)
	case "WARN":
		return New(WARN)
	case "ERROR":
		return New(ERROR)
	default:
		return New(INFO)
	}
}

// logEntry represents a structured log entry
type logEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	RequestID string                 `json:"request_id,omitempty"`
	Method    string                 `json:"method,omitempty"`
	Path      string                 `json:"path,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
	IP        string                 `json:"ip,omitempty"`
	Duration  string                 `json:"duration,omitempty"`
	Status    int                    `json:"status,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

func (l *logger) log(ctx context.Context, level LogLevel, msg string, fields ...Field) {
	if level < l.level {
		return
	}

	entry := logEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     levelNames[level],
		Message:   msg,
		Fields:    make(map[string]interface{}),
	}

	// Extract request context if available
	if req, ok := ctx.Value("request").(*http.Request); ok {
		entry.Method = req.Method
		entry.Path = req.URL.Path
		entry.UserAgent = req.UserAgent()
		entry.IP = getClientIP(req)
	}

	// Extract request ID if available
	if requestID, ok := ctx.Value("request_id").(string); ok {
		entry.RequestID = requestID
	}

	// Extract duration if available
	if duration, ok := ctx.Value("duration").(time.Duration); ok {
		entry.Duration = duration.String()
	}

	// Extract status if available
	if status, ok := ctx.Value("status").(int); ok {
		entry.Status = status
	}

	// Add custom fields
	for _, field := range fields {
		entry.Fields[field.Key] = field.Value
	}

	// Convert to JSON
	jsonData, err := json.Marshal(entry)
	if err != nil {
		log.Printf("Failed to marshal log entry: %v", err)
		return
	}

	log.Println(string(jsonData))
}

func (l *logger) Debug(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, DEBUG, msg, fields...)
}

func (l *logger) Info(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, INFO, msg, fields...)
}

func (l *logger) Warn(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, WARN, msg, fields...)
}

func (l *logger) Error(ctx context.Context, msg string, fields ...Field) {
	l.log(ctx, ERROR, msg, fields...)
}

// Helper functions to create fields
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

func Float(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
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

// GetRequestID extracts request ID from context
func GetRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value("request_id").(string); ok {
		return requestID
	}
	return ""
} 