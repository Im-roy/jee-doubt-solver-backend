# JEE Doubt Solver Backend API Documentation

## Overview

The JEE Doubt Solver Backend provides a comprehensive API for managing educational content, user authentication, and doubt resolution for JEE (Joint Entrance Examination) preparation. This API follows RESTful principles and provides structured JSON responses.

**Base URL**: `http://localhost:8080`  
**API Version**: `v1`  
**Content Type**: `application/json`

## Authentication

The API uses OTP-based authentication for user management. Users can sign up and log in using their mobile number, with OTP verification for security.

## API Endpoints

### 1. Health Check

#### GET /health

Check the health status of the API server.

**Request**
```http
GET /health
```

**Response**
```json
{
  "status": "ok"
}
```

**Status Codes**
- `200 OK` - Server is healthy and running

**Example**
```bash
curl -X GET http://localhost:8080/health
```

---

### 2. Authentication Endpoints

#### POST /api/v1/auth/signup-initiate

Initiate the user signup process by sending an OTP to the provided mobile number.

**Request**
```http
POST /api/v1/auth/signup-initiate
Content-Type: application/json
```

**Request Body**
```json
{
  "name": "string",
  "email": "string",
  "mobile_number": "string"
}
```

**Field Descriptions**
- `name` (required): Full name of the user
- `email` (required): Valid email address of the user
- `mobile_number` (required): Mobile number in international format (e.g., "1234567890")

**Response**
```json
{
  "message": "OTP sent to mobile",
  "otp_id": "uuid-string"
}
```

**Status Codes**
- `200 OK` - OTP sent successfully
- `400 Bad Request` - Invalid request body or missing fields
- `500 Internal Server Error` - Failed to initiate signup

**Example**
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup-initiate \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "mobile_number": "1234567890"
  }'
```

---

#### POST /api/v1/auth/login

Initiate the login process by sending an OTP to the registered mobile number.

**Request**
```http
POST /api/v1/auth/login
Content-Type: application/json
```

**Request Body**
```json
{
  "mobile_number": "string"
}
```

**Field Descriptions**
- `mobile_number` (required): Registered mobile number

**Response**
```json
{
  "message": "OTP sent to mobile",
  "session_id": "uuid-string"
}
```

**Status Codes**
- `200 OK` - OTP sent successfully
- `400 Bad Request` - Invalid mobile number
- `500 Internal Server Error` - Failed to initiate login

**Example**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "mobile_number": "1234567890"
  }'
```

---

#### POST /api/v1/auth/verify-otp

Verify the OTP and complete the authentication process.

**Request**
```http
POST /api/v1/auth/verify-otp
Content-Type: application/json
```

**Request Body**
```json
{
  "session_id": "string",
  "otp": "string"
}
```

**Field Descriptions**
- `session_id` (required): Session ID received from login/signup
- `otp` (required): OTP code sent to mobile number

**Response**
```json
{
  "message": "login successful",
  "access_token": "jwt-token-string",
  "user": {
    "id": "string",
    "name": "string",
    "email": "string",
    "mobile_number": "string"
  }
}
```

**Status Codes**
- `200 OK` - Authentication successful
- `400 Bad Request` - Invalid request body
- `401 Unauthorized` - Invalid OTP or expired session

**Example**
```bash
curl -X POST http://localhost:8080/api/v1/auth/verify-otp \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "session-uuid-here",
    "otp": "123456"
  }'
```

---

### 3. Educational Content Endpoints

#### GET /api/v1/subjects

Retrieve all subjects available for a specific class.

**Request**
```http
GET /api/v1/subjects?class={class}
```

**Query Parameters**
- `class` (required): Class level (e.g., "11", "12")

**Response**
```json
{
  "class": "string",
  "subjects": [
    {
      "name": "string",
      "image_url": "string",
      "chapter_count": "integer"
    }
  ]
}
```

**Field Descriptions**
- `class`: The class level requested
- `subjects`: Array of available subjects
  - `name`: Subject name (e.g., "Physics", "Chemistry", "Math")
  - `image_url`: URL to subject icon/image
  - `chapter_count`: Total number of chapters in the subject

**Status Codes**
- `200 OK` - Subjects retrieved successfully
- `400 Bad Request` - Missing class parameter
- `500 Internal Server Error` - Failed to fetch subjects

**Example**
```bash
curl -X GET "http://localhost:8080/api/v1/subjects?class=12"
```

**Sample Response**
```json
{
  "class": "12",
  "subjects": [
    {
      "name": "Physics",
      "image_url": "https://cdn.yoursite.com/icons/physics.png",
      "chapter_count": 15
    },
    {
      "name": "Chemistry",
      "image_url": "https://cdn.yoursite.com/icons/chemistry.png",
      "chapter_count": 14
    },
    {
      "name": "Math",
      "image_url": "https://cdn.yoursite.com/icons/math.png",
      "chapter_count": 16
    }
  ]
}
```

---

#### GET /api/v1/chapters

Retrieve all chapters available for a specific subject in a class.

**Request**
```http
GET /api/v1/chapters?class={class}&subject={subject}
```

**Query Parameters**
- `class` (required): Class level (e.g., "11", "12")
- `subject` (required): Subject name (e.g., "Physics", "Chemistry", "Math")

**Response**
```json
{
  "class": "string",
  "subject": "string",
  "chapters": [
    {
      "id": "string",
      "name": "string",
      "short_description": "string"
    }
  ]
}
```

**Field Descriptions**
- `class`: The class level requested
- `subject`: The subject name requested
- `chapters`: Array of available chapters
  - `id`: Unique chapter identifier
  - `name`: Chapter name
  - `short_description`: Brief description of the chapter content

**Status Codes**
- `200 OK` - Chapters retrieved successfully
- `400 Bad Request` - Missing required parameters
- `500 Internal ServerError` - Failed to fetch chapters

**Example**
```bash
curl -X GET "http://localhost:8080/api/v1/chapters?class=12&subject=Physics"
```

**Sample Response**
```json
{
  "class": "12",
  "subject": "Physics",
  "chapters": [
    {
      "id": "ch_001",
      "name": "Electric Charges and Fields",
      "short_description": "Study of electric charges, Coulomb's law, and electric field concepts"
    },
    {
      "id": "ch_002",
      "name": "Electrostatic Potential and Capacitance",
      "short_description": "Electric potential, equipotential surfaces, and capacitor behavior"
    }
  ]
}
```

---

#### GET /api/v1/chapters/content

Retrieve detailed content for a specific chapter including formulas, examples, practice questions, and metadata.

**Request**
```http
GET /api/v1/chapters/content?chapter_id={chapter_id}&class={class}
```

**Query Parameters**
- `chapter_id` (required): Unique identifier of the chapter (e.g., "ch_motion_straight_line")
- `class` (required): Class level (e.g., "11", "12")

**Response**
```json
{
  "chapter_id": "string",
  "class": "string",
  "subject": "string",
  "name": "string",
  "content": {
    "overview": "string",
    "key_concepts": ["string"],
    "formulas": [
      {
        "name": "string",
        "formula": "string",
        "description": "string"
      }
    ],
    "examples": [
      {
        "question": "string",
        "solution": "string",
        "explanation": "string"
      }
    ],
    "practice_questions": [
      {
        "id": "string",
        "question": "string",
        "options": ["string"],
        "correct_answer": "string",
        "explanation": "string"
      }
    ],
    "summary": "string"
  },
  "metadata": {
    "difficulty_level": "string",
    "estimated_time": "string",
    "prerequisites": ["string"],
    "related_chapters": ["string"]
  }
}
```

**Field Descriptions**
- `chapter_id`: Unique identifier of the chapter
- `class`: The class level
- `subject`: The subject name
- `name`: Chapter name
- `content`: Detailed chapter content
  - `overview`: Comprehensive introduction to the chapter
  - `key_concepts`: Array of important concepts to understand
  - `formulas`: Array of relevant formulas with explanations
  - `examples`: Solved examples with step-by-step solutions
  - `practice_questions`: Multiple choice questions for practice
  - `summary`: Chapter summary and key takeaways
- `metadata`: Additional information about the chapter
  - `difficulty_level`: Difficulty rating (Beginner, Intermediate, Advanced)
  - `estimated_time`: Estimated time to complete the chapter
  - `prerequisites`: Required knowledge before studying this chapter
  - `related_chapters`: Related chapters for further study

**Status Codes**
- `200 OK` - Chapter content retrieved successfully
- `400 Bad Request` - Missing required parameters
- `404 Not Found` - Chapter content not found
- `500 Internal Server Error` - Failed to fetch chapter content

**Example**
```bash
curl -X GET "http://localhost:8080/api/v1/chapters/content?chapter_id=ch_motion_straight_line&class=11"
```

**Sample Response**
```json
{
  "chapter_id": "ch_motion_straight_line",
  "class": "11",
  "subject": "physics",
  "name": "Motion in a Straight Line",
  "content": {
    "overview": "Motion in a straight line is the foundation of kinematics...",
    "key_concepts": [
      "Displacement vs Distance",
      "Average and Instantaneous Velocity",
      "Equations of Motion"
    ],
    "formulas": [
      {
        "name": "First Equation of Motion",
        "formula": "v = u + at",
        "description": "Final velocity equals initial velocity plus acceleration times time"
      }
    ],
    "examples": [
      {
        "question": "A car starts from rest and accelerates uniformly...",
        "solution": "Given: u = 0 m/s, a = 2 m/s², t = 10 s...",
        "explanation": "This example demonstrates the use of first and second equations of motion..."
      }
    ],
    "practice_questions": [
      {
        "id": "pq_001",
        "question": "Which of the following is a vector quantity?",
        "options": ["Distance", "Displacement", "Speed", "Time"],
        "correct_answer": "Displacement",
        "explanation": "Displacement is a vector quantity because it has both magnitude and direction."
      }
    ],
    "summary": "Motion in a straight line introduces the fundamental concepts of kinematics..."
  },
  "metadata": {
    "difficulty_level": "Beginner",
    "estimated_time": "4-5 hours",
    "prerequisites": [
      "Basic algebra",
      "Understanding of units and measurements"
    ],
    "related_chapters": [
      "ch_motion_plane",
      "ch_laws_of_motion"
    ]
  }
}
```

---

## Error Handling

### Error Response Format

All error responses follow a consistent format:

```json
{
  "error": "string"
}
```

### Common Error Status Codes

- `400 Bad Request` - Invalid request parameters or body
- `401 Unauthorized` - Authentication required or failed
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server-side error

### Error Examples

**Missing Required Parameter**
```json
{
  "error": "Missing 'class' query param"
}
```

**Invalid Request Body**
```json
{
  "error": "invalid request body"
}
```

**Authentication Failure**
```json
{
  "error": "Invalid OTP"
}
```

---

## Request/Response Headers

### Standard Headers

**Request Headers**
- `Content-Type: application/json` - For POST requests
- `Authorization: Bearer {token}` - For authenticated endpoints (future use)

**Response Headers**
- `Content-Type: application/json` - All responses
- `Access-Control-Allow-Origin: *` - CORS support
- `Access-Control-Allow-Methods: GET, POST, OPTIONS` - Allowed methods
- `Access-Control-Allow-Headers: Content-Type, Authorization` - Allowed headers

---

## Rate Limiting

Currently, the API does not implement rate limiting. However, it's recommended to:
- Limit OTP requests to prevent abuse
- Implement rate limiting for production deployments
- Monitor API usage patterns

---

## Security Considerations

### OTP Security
- OTPs are time-limited and single-use
- Failed attempts are logged for security monitoring
- OTP generation uses secure random number generation

### Data Protection
- Sensitive data (OTPs, tokens) are masked in logs
- User passwords are not stored (OTP-based authentication)
- All API communications should use HTTPS in production

### Input Validation
- All input parameters are validated
- SQL injection protection through parameterized queries
- XSS protection through proper output encoding

---

## Development and Testing

### Local Development

**Prerequisites**
- Go 1.22.11 or higher
- CGO disabled (set `CGO_ENABLED=0`)

**Running the Server**
```bash
# Set log level
export LOG_LEVEL=DEBUG

# Disable CGO and run
export CGO_ENABLED=0 && go run cmd/main.go
```

**Testing Endpoints**
```bash
# Health check
curl http://localhost:8080/health

# Test subjects endpoint
curl "http://localhost:8080/api/v1/subjects?class=12"

# Test authentication
curl -X POST http://localhost:8080/api/v1/auth/signup-initiate \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"test@example.com","mobile_number":"1234567890"}'
```

### Logging

The API includes comprehensive logging:
- Request/response logging with unique IDs
- Performance metrics (response time)
- Error logging with context
- Configurable log levels (DEBUG, INFO, WARN, ERROR)

**Setting Log Level**
```bash
export LOG_LEVEL=DEBUG  # For development
export LOG_LEVEL=INFO   # For production
export LOG_LEVEL=WARN   # For minimal logging
```

---

## Future Enhancements

### Planned Features
- **User Management**: User profiles, preferences, and settings
- **Doubt Submission**: Submit and track doubt questions
- **Expert Responses**: Expert answers to student doubts
- **Progress Tracking**: Student learning progress and analytics
- **Content Management**: Admin interface for managing educational content
- **Search and Filter**: Advanced search capabilities for content
- **Notifications**: Push notifications for OTPs and updates

### API Versioning
- Current version: `v1`
- Future versions will maintain backward compatibility
- Deprecation notices will be provided in advance

---

## Support and Contact

For API support, documentation updates, or feature requests:
- **Repository**: JEE Doubt Solver Backend
- **Documentation**: This file and `docs/LOGGING.md`
- **Testing**: Use the provided test scripts in `scripts/` directory

---

## Changelog

### Version 1.0.0
- Initial API release
- OTP-based authentication system
- Basic educational content endpoints
- Comprehensive logging system
- CORS support for web applications
- Health check endpoint
- Structured error handling

---

*Last Updated: August 27, 2025*
*API Version: 1.0.0* 