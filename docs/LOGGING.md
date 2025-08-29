# Logging System Documentation

## Overview

This document describes the comprehensive logging system implemented for the JEE Doubt Solver Backend API. The system provides structured logging with request tracking, performance monitoring, and configurable log levels.

## Features

- **Structured JSON Logging**: All logs are output in structured JSON format for easy parsing and analysis
- **Request Tracking**: Each request gets a unique ID for tracing through the system
- **Performance Monitoring**: Request duration and status codes are automatically logged
- **Configurable Log Levels**: Support for DEBUG, INFO, WARN, and ERROR levels
- **Environment-based Configuration**: Different logging configurations for development, staging, and production
- **Sensitive Data Masking**: Automatic masking of sensitive fields like OTP, tokens, and passwords

## Log Levels

### DEBUG
- Detailed information for debugging
- Request/response details
- Service method calls
- Database queries

### INFO
- General application flow
- Request start/completion
- Successful operations
- Performance metrics

### WARN
- Non-critical issues
- Deprecated feature usage
- Performance degradation warnings

### ERROR
- Application errors
- Failed operations
- System failures
- Security violations

## Configuration

### Environment Variables

Set the `LOG_LEVEL` environment variable to control logging verbosity:

```bash
# Development - verbose logging
export LOG_LEVEL=DEBUG

# Production - minimal logging
export LOG_LEVEL=WARN

# Default level
export LOG_LEVEL=INFO
```

### Configuration File

The logging configuration is defined in `configs/logging.yaml`:

```yaml
# Default logging level
default_level: "INFO"

# Environment-specific configurations
environments:
  development:
    level: "DEBUG"
  production:
    level: "WARN"
```

## Log Format

### Request Log Entry

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "level": "INFO",
  "message": "Request started",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "method": "POST",
  "path": "/api/v1/auth/signup-initiate",
  "query": "",
  "user_agent": "Mozilla/5.0...",
  "ip": "192.168.1.100",
  "fields": {
    "endpoint": "/api/v1/auth/signup-initiate"
  }
}
```

### Response Log Entry

```json
{
  "timestamp": "2024-01-15T10:30:01Z",
  "level": "INFO",
  "message": "Request completed successfully",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": 200,
  "duration": "1.234s",
  "fields": {}
}
```

### Error Log Entry

```json
{
  "timestamp": "2024-01-15T10:30:01Z",
  "level": "ERROR",
  "message": "Failed to decode signup request body",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "fields": {
    "error": "invalid character '}' looking for beginning of value",
    "endpoint": "/api/v1/auth/signup-initiate"
  }
}
```

## API Endpoints Logging

### Authentication Endpoints

#### POST /api/v1/auth/signup-initiate
- **Start**: Logs request initiation with user details (masked)
- **Success**: Logs successful OTP generation
- **Error**: Logs validation and service errors

#### POST /api/v1/auth/login
- **Start**: Logs login attempt with mobile number
- **Success**: Logs successful OTP generation
- **Error**: Logs authentication failures

#### POST /api/v1/auth/verify-otP
- **Start**: Logs OTP verification attempt
- **Success**: Logs successful authentication
- **Error**: Logs invalid OTP and verification failures

### Data Endpoints

#### GET /api/v1/subjects
- **Start**: Logs request with class parameter
- **Success**: Logs successful data retrieval with count
- **Error**: Logs missing parameters and service errors

#### GET /api/v1/chapters
- **Start**: Logs request with class and subject parameters
- **Success**: Logs successful data retrieval with count
- **Error**: Logs missing parameters and service errors

#### GET /health
- **Info**: Logs health check requests

## Middleware

### LoggingMiddleware

The `LoggingMiddleware` automatically wraps all HTTP requests and provides:

1. **Request ID Generation**: Unique UUID for each request
2. **Request Context**: Method, path, query parameters, user agent, and IP
3. **Performance Tracking**: Request duration measurement
4. **Response Status**: HTTP status code logging
5. **Error Detection**: Automatic error level for 4xx/5xx responses

### Usage

```go
// Apply to all routes
r.Use(LoggingMiddleware(logger))

// Apply to specific route groups
r.Route("/api/v1", func(r chi.Router) {
    r.Use(LoggingMiddleware(logger))
    // ... routes
})
```

## Best Practices

### 1. Sensitive Data Handling
- Never log passwords, OTPs, or access tokens
- Use the `mask_sensitive_fields` configuration
- Log only necessary identifiers for debugging

### 2. Performance Considerations
- Use appropriate log levels for production
- Avoid logging large data structures
- Use structured fields instead of string concatenation

### 3. Error Logging
- Always include error details
- Add context information (user ID, request parameters)
- Use consistent error message formats

### 4. Request Tracing
- Include request ID in all related log entries
- Use correlation IDs for cross-service calls
- Maintain request context throughout the call chain

## Monitoring and Analysis

### Log Aggregation
- Use tools like ELK Stack, Fluentd, or CloudWatch
- Parse JSON logs for structured analysis
- Create dashboards for request patterns and errors

### Metrics to Track
- Request volume by endpoint
- Response time percentiles
- Error rates by type
- User agent and IP patterns

### Alerting
- Set up alerts for high error rates
- Monitor response time degradation
- Alert on authentication failures

## Troubleshooting

### Common Issues

1. **Missing Request IDs**: Ensure LoggingMiddleware is applied before other middleware
2. **High Log Volume**: Adjust LOG_LEVEL environment variable
3. **Performance Impact**: Review log field inclusion and masking rules

### Debug Mode

Enable debug logging for troubleshooting:

```bash
export LOG_LEVEL=DEBUG
```

This will provide detailed information about:
- Request processing steps
- Service method calls
- Database operations
- Response generation

## Future Enhancements

- **Log Rotation**: Implement log file rotation and archival
- **Remote Logging**: Support for remote log aggregation services
- **Custom Formatters**: Additional log output formats (text, CSV)
- **Metrics Integration**: Prometheus metrics alongside logs
- **Sampling**: Configurable log sampling for high-traffic scenarios 