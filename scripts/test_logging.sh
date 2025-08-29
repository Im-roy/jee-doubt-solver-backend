#!/bin/bash

# Test script for the logging system
# This script demonstrates different logging levels and API calls

echo "🚀 Testing JEE Doubt Solver Backend Logging System"
echo "=================================================="

# Set different log levels and test
LOG_LEVELS=("DEBUG" "INFO" "WARN" "ERROR")

for level in "${LOG_LEVELS[@]}"; do
    echo ""
    echo "📝 Testing with LOG_LEVEL=$level"
    echo "--------------------------------"
    
    export LOG_LEVEL=$level
    
    # Start the server in background
    echo "Starting server with LOG_LEVEL=$level..."
    go run cmd/main.go &
    SERVER_PID=$!
    
    # Wait for server to start
    sleep 3
    
    # Test health endpoint
    echo "Testing health endpoint..."
    curl -s http://localhost:8080/health
    
    # Test subjects endpoint
    echo ""
    echo "Testing subjects endpoint..."
    curl -s "http://localhost:8080/api/v1/subjects?class=12"
    
    # Test chapters endpoint
    echo ""
    echo "Testing chapters endpoint..."
    curl -s "http://localhost:8080/api/v1/chapters?class=12&subject=Physics"
    
    # Test auth endpoints
    echo ""
    echo "Testing signup initiation..."
    curl -s -X POST http://localhost:8080/api/v1/auth/signup-initiate \
        -H "Content-Type: application/json" \
        -d '{"name":"Test User","email":"test@example.com","mobile_number":"1234567890"}'
    
    echo ""
    echo "Testing login..."
    curl -s -X POST http://localhost:8080/api/v1/auth/login \
        -H "Content-Type: application/json" \
        -d '{"mobile_number":"1234567890"}'
    
    # Stop the server
    echo ""
    echo "Stopping server..."
    kill $SERVER_PID
    wait $SERVER_PID 2>/dev/null
    
    echo "✅ Test completed for LOG_LEVEL=$level"
    echo ""
    echo "Press Enter to continue to next log level..."
    read -r
done

echo "🎉 All logging tests completed!"
echo ""
echo "📊 Log Analysis Tips:"
echo "1. Check the console output for structured JSON logs"
echo "2. Each request gets a unique request_id for tracing"
echo "3. Request duration and status codes are automatically logged"
echo "4. Different log levels show varying amounts of detail"
echo "5. Sensitive data like OTPs and tokens are automatically masked"
echo ""
echo "🔧 To run with custom log level:"
echo "   export LOG_LEVEL=DEBUG && go run cmd/main.go"
echo ""
echo "📚 See docs/LOGGING.md for detailed documentation" 