# Evently API Documentation

## Overview

The Evently API is a comprehensive event management and booking system that provides endpoints for managing events, bookings, users, analytics, and waitlists. The API follows RESTful principles and uses JSON for data exchange.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Getting a Test Token

For development/testing purposes, you can get a test token:

```http
GET /api/v1/test/token
```

## Rate Limiting

- General API: 100 requests per minute
- Booking endpoints: 10 requests per minute
- Rate limit headers are included in responses

## Response Format

All API responses follow a consistent format:

### Success Response
```json
{
  "success": true,
  "data": { ... }
}
```

### Error Response
```json
{
  "success": false,
  "error": "Error message",
  "code": "ERROR_CODE",
  "data": { ... }
}
```

### Paginated Response
```json
{
  "success": true,
  "data": [ ... ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

## Data Models

### User
```json
{
  "id": "uuid",
  "email": "user@example.com",
  "name": "John Doe",
  "phone": "+1234567890",
  "metadata": {},
  "created_at": "2024-01-01T00:00:00Z"
}
```

### Event
```json
{
  "id": "uuid",
  "organizer_id": "uuid",
  "name": "Tech Conference 2024",
  "venue": "Convention Center",
  "address": "123 Main St, City, State",
  "start_time": "2024-06-01T09:00:00Z",
  "end_time": "2024-06-01T17:00:00Z",
  "capacity": 500,
  "tickets_sold": 0,
  "is_seated": true,
  "metadata": {},
  "created_at": "2024-01-01T00:00:00Z",
  "seats_left": 500,
  "seats": []
}
```

### Booking
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "event_id": "uuid",
  "qty": 2,
  "status": "active",
  "price_cents": 5000,
  "currency": "USD",
  "idempotency_key": "unique-key",
  "comment": "Special seating request",
  "created_at": "2024-01-01T00:00:00Z",
  "user": { ... },
  "event": { ... },
  "seat_bookings": []
}
```

### Seat
```json
{
  "id": "uuid",
  "event_id": "uuid",
  "seat_label": "A1",
  "section": "VIP",
  "row_label": "A",
  "status": "available",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### WaitlistEntry
```json
{
  "id": "uuid",
  "event_id": "uuid",
  "user_id": "uuid",
  "requested_qty": 2,
  "created_at": "2024-01-01T00:00:00Z",
  "user": { ... },
  "event": { ... }
}
```

## API Endpoints

### Health Check Endpoints

#### Health Check
```http
GET /health
```
Returns the health status of the API.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T00:00:00Z",
  "version": "1.0.0",
  "service": "evently-api"
}
```

#### Readiness Check
```http
GET /ready
```
Checks if the service is ready to handle requests.

#### Liveness Check
```http
GET /live
```
Checks if the service is alive.

### Public Endpoints

#### List Events
```http
GET /events
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20, max: 100)
- `from` (optional): Filter events from date (RFC3339 format)
- `to` (optional): Filter events to date (RFC3339 format)
- `is_seated` (optional): Filter by seated events (true/false)

**Response:** Paginated list of events

#### Get Event
```http
GET /events/{id}
```

**Response:** Event details

#### Get Event Capacity
```http
GET /events/{id}/capacity
```

**Response:**
```json
{
  "success": true,
  "data": {
    "capacity": 500,
    "sold": 250,
    "available": 250
  }
}
```

#### Get Available Seats
```http
GET /events/{id}/seats
```

**Response:** List of available seats (only for seated events)

#### Get Events by Organizer
```http
GET /organizers/{id}/events
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated list of events by organizer

### Protected Endpoints (Require Authentication)

#### User Management

##### Get User Profile
```http
GET /users/{id}
```

**Response:** User details (only own profile or admin)

##### Update User Profile
```http
PUT /users/{id}
```

**Request Body:**
```json
{
  "email": "newemail@example.com",
  "name": "New Name",
  "phone": "+1234567890",
  "metadata": {}
}
```

**Response:** Updated user details

##### Delete User
```http
DELETE /users/{id}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message": "User deleted successfully"
  }
}
```

##### Get User Bookings
```http
GET /users/{id}/bookings
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated list of user's bookings

#### Booking Management

##### Create Booking
```http
POST /events/{id}/book
```

**Rate Limited:** 10 requests per minute

**Request Body:**
```json
{
  "qty": 2,
  "idempotency_key": "unique-booking-key-123",
  "seat_ids": ["uuid1", "uuid2"],
  "comment": "Special seating request"
}
```

**Response:** Created booking details

**Special Response for Sold Out Events:**
```json
{
  "success": false,
  "error": "event sold out: requested 2, available 0",
  "code": "EVENT_SOLD_OUT",
  "data": {
    "waitlisted": true
  }
}
```

##### Get Booking
```http
GET /bookings/{id}
```

**Response:** Booking details

##### Cancel Booking
```http
POST /bookings/{id}/cancel
```

**Request Body:**
```json
{
  "comment": "Reason for cancellation"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message": "Booking cancelled successfully"
  }
}
```

#### Waitlist Management

##### Join Waitlist
```http
POST /events/{id}/waitlist
```

**Request Body:**
```json
{
  "requested_qty": 2
}
```

**Response:** Waitlist entry details

##### Leave Waitlist
```http
DELETE /events/{id}/waitlist
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message": "Left waitlist successfully"
  }
}
```

##### Get Waitlist Status
```http
GET /events/{id}/waitlist/status
```

**Response:**
```json
{
  "success": true,
  "data": {
    "on_waitlist": true,
    "entry": { ... },
    "position": 5
  }
}
```

#### Analytics

##### Get General Analytics
```http
GET /analytics
```

**Query Parameters:**
- `from` (optional): Start date (RFC3339, default: 30 days ago)
- `to` (optional): End date (RFC3339, default: now)

**Response:**
```json
{
  "success": true,
  "data": {
    "total_bookings": 1500,
    "total_revenue_cents": 7500000,
    "average_booking_value_cents": 5000,
    "capacity_utilization": 0.75,
    "most_popular_events": [...]
  }
}
```

##### Get Popular Events
```http
GET /analytics/popular-events
```

**Query Parameters:**
- `limit` (optional): Number of events (default: 10, max: 100)

**Response:** List of most popular events

##### Get Revenue Analytics
```http
GET /analytics/revenue
```

**Query Parameters:**
- `from` (optional): Start date (RFC3339)
- `to` (optional): End date (RFC3339)

**Response:**
```json
{
  "success": true,
  "data": {
    "total_revenue": 75000,
    "average_revenue": 5000,
    "period": {
      "from": "2024-01-01T00:00:00Z",
      "to": "2024-01-31T23:59:59Z"
    }
  }
}
```

##### Get Event Analytics
```http
GET /events/{id}/analytics
```

**Query Parameters:**
- `from` (optional): Start date (RFC3339)
- `to` (optional): End date (RFC3339)

**Response:** Event-specific analytics

##### Get Event Bookings
```http
GET /events/{id}/bookings
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated list of event bookings

##### Get Booking Audit Trail
```http
GET /bookings/{id}/audit
```

**Response:** Booking audit trail

##### Get Event Audit Trail
```http
GET /events/{id}/audit
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated event audit trail

### Admin Endpoints

#### Event Management

##### Create Event
```http
POST /admin/events
```

**Request Body:**
```json
{
  "name": "Tech Conference 2024",
  "venue": "Convention Center",
  "address": "123 Main St, City, State",
  "start_time": "2024-06-01T09:00:00Z",
  "end_time": "2024-06-01T17:00:00Z",
  "capacity": 500,
  "is_seated": true,
  "metadata": {}
}
```

**Response:** Created event details

##### Update Event
```http
PUT /admin/events/{id}
```

**Request Body:** Same as create event (all fields optional)

**Response:** Updated event details

##### Delete Event
```http
DELETE /admin/events/{id}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message": "Event deleted successfully"
  }
}
```

##### Get Event Waitlist (Admin)
```http
GET /admin/events/{id}/waitlist
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated waitlist entries

#### User Management

##### List All Users
```http
GET /admin/users
```

**Query Parameters:**
- `page` (optional): Page number
- `page_size` (optional): Items per page

**Response:** Paginated list of all users

### Authentication Endpoints

#### Register User
```http
POST /auth/register
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "name": "John Doe",
  "phone": "+1234567890",
  "metadata": {}
}
```

**Response:** Created user details

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `NOT_FOUND` | 404 | Resource not found |
| `INVALID_INPUT` | 400 | Invalid input data |
| `UNAUTHORIZED` | 401 | Authentication required |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `CONFLICT` | 409 | Resource conflict |
| `TOO_MANY_REQUESTS` | 429 | Rate limit exceeded |
| `EVENT_SOLD_OUT` | 409 | Event is sold out |
| `SEAT_NOT_AVAILABLE` | 409 | Seat is not available |
| `BOOKING_NOT_FOUND` | 404 | Booking not found |
| `BOOKING_ALREADY_CANCELLED` | 400 | Booking already cancelled |
| `INVALID_BOOKING_QUANTITY` | 400 | Invalid booking quantity |
| `EVENT_CAPACITY_EXCEEDED` | 409 | Event capacity exceeded |
| `DUPLICATE_BOOKING` | 409 | Duplicate booking attempt |
| `RESERVATION_EXPIRED` | 410 | Reservation has expired |
| `INVALID_SEAT_SELECTION` | 400 | Invalid seat selection |
| `INTERNAL_SERVER_ERROR` | 500 | Internal server error |

## Status Values

### Booking Status
- `active`: Booking is active and valid
- `cancelled`: Booking has been cancelled
- `refunded`: Booking has been refunded

### Seat Status
- `available`: Seat is available for booking
- `reserved`: Seat is temporarily reserved
- `sold`: Seat has been sold

## Best Practices

### Idempotency
- Always include a unique `idempotency_key` when creating bookings
- This prevents duplicate bookings in case of network retries

### Rate Limiting
- Respect rate limits, especially for booking endpoints
- Check response headers for rate limit information

### Error Handling
- Always check the `success` field in responses
- Handle specific error codes appropriately
- Implement retry logic for transient errors

### Pagination
- Use pagination for list endpoints to improve performance
- Default page size is 20, maximum is 100

### Date Formats
- All dates use RFC3339 format (ISO 8601)
- Example: `2024-01-01T09:00:00Z`

## Example Usage

### Creating a Booking

1. First, get a test token:
```bash
curl -X GET http://localhost:8080/api/v1/test/token
```

2. Create a booking:
```bash
curl -X POST http://localhost:8080/api/v1/events/{event-id}/book \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "qty": 2,
    "idempotency_key": "booking-123-456",
    "seat_ids": ["seat-uuid-1", "seat-uuid-2"],
    "comment": "VIP seating preferred"
  }'
```

### Getting Event Details
```bash
curl -X GET http://localhost:8080/api/v1/events/{event-id}
```

### Listing Events
```bash
curl -X GET "http://localhost:8080/api/v1/events?page=1&page_size=10&is_seated=true"
```

## Metrics

The API exposes Prometheus metrics at `/metrics` endpoint for monitoring and observability.

## Configuration

The API can be configured through environment variables or configuration files. Key configuration options include:

- Database connection settings
- Redis configuration
- JWT secret and expiration
- Rate limiting settings
- Logging configuration

See `config.yaml` for all available configuration options.
