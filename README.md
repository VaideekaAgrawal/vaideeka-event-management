# Evently - Event Booking Platform Backend

A scalable, production-ready backend system for event booking and management built with Go, featuring high concurrency handling, real-time analytics, and robust error handling.

## 🚀 Features

### Core Features
- **Event Management**: Create, update, and manage events with capacity tracking
- **Booking System**: Handle ticket bookings with atomic transactions and concurrency control
- **Seat Management**: Support for both general admission and seat-specific events
- **Waitlist System**: FIFO waitlist processing with automatic notifications
- **User Management**: User registration, authentication, and profile management
- **Analytics**: Real-time booking analytics and reporting

### Technical Features
- **Concurrency Control**: Atomic operations with optimistic locking and retry mechanisms
- **Rate Limiting**: Redis-based rate limiting with configurable limits per endpoint
- **Background Workers**: Asynq-based job processing for waitlist and analytics
- **Caching**: Redis caching for improved performance
- **Monitoring**: Prometheus metrics and structured logging
- **Database**: PostgreSQL with CockroachDB compatibility for scalability
- **API**: RESTful API with comprehensive error handling and validation

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Load Balancer │    │   API Gateway   │    │   CDN/Static    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │   API Servers   │
                    │   (Go/Gin)      │
                    └─────────────────┘
                                 │
         ┌───────────────────────┼───────────────────────┐
         │                       │                       │
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │     Redis       │    │  Background     │
│  (CockroachDB)  │    │   (Cache/Queue) │    │    Workers      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL/CockroachDB
- **Cache/Queue**: Redis
- **Background Jobs**: Asynq
- **Authentication**: JWT
- **Monitoring**: Prometheus
- **Logging**: Logrus
- **Containerization**: Docker
- **Configuration**: Viper

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+ or CockroachDB
- Redis 6+
- Docker (optional)
- Make (optional)

## 🚀 Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd evently
cp env.example .env
# Edit .env with your configuration
```

### 2. Database Setup

```bash
# Start PostgreSQL (using Docker)
docker run --name postgres -e POSTGRES_PASSWORD=password -e POSTGRES_USER=evently -e POSTGRES_DB=evently -p 5432:5432 -d postgres:15

# Run migrations
./scripts/migrate.sh

# Seed sample data (optional)
./scripts/seed.sh
```

### 3. Redis Setup

```bash
# Start Redis (using Docker)
docker run --name redis -p 6379:6379 -d redis:7-alpine
```

### 4. Run the Application

```bash
# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go

# Run the worker (in another terminal)
go run cmd/worker/main.go
```

### 5. Using Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

## 📖 API Documentation

### Authentication

All protected endpoints require a JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Core Endpoints

#### Events
- `GET /api/v1/events` - List events with filtering
- `GET /api/v1/events/:id` - Get event details
- `POST /api/v1/events/:id/book` - Book tickets
- `GET /api/v1/events/:id/capacity` - Get capacity information
- `GET /api/v1/events/:id/seats` - Get available seats (for seated events)

#### Bookings
- `GET /api/v1/users/:id/bookings` - Get user bookings
- `GET /api/v1/bookings/:id` - Get booking details
- `POST /api/v1/bookings/:id/cancel` - Cancel booking

#### Waitlist
- `POST /api/v1/events/:id/waitlist` - Join waitlist
- `DELETE /api/v1/events/:id/waitlist` - Leave waitlist
- `GET /api/v1/events/:id/waitlist/status` - Check waitlist status

#### Analytics (Admin)
- `GET /api/v1/analytics` - Get overall analytics
- `GET /api/v1/analytics/popular-events` - Get popular events
- `GET /api/v1/events/:id/analytics` - Get event-specific analytics

### Example Requests

#### Create a Booking

```bash
curl -X POST http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440000/book \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "qty": 2,
    "idempotency_key": "unique-request-id-123",
    "comment": "VIP tickets please"
  }'
```

#### Join Waitlist

```bash
curl -X POST http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440000/waitlist \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "requested_qty": 1
  }'
```

## 🔧 Configuration

The application supports configuration through:

1. **Config file**: `config.yaml`
2. **Environment variables**: See `env.example`
3. **Command line flags** (for some settings)

### Key Configuration Options

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  environment: "development"

database:
  host: "localhost"
  port: 5432
  user: "evently"
  password: "password"
  name: "evently"

redis:
  host: "localhost"
  port: 6379

jwt:
  secret: "your-secret-key"
  expiration: "24h"

rate_limit:
  enabled: true
  default_requests: 100
  default_window: "1m"
  booking_requests: 10
  booking_window: "1m"
```

## 🏗️ Concurrency & Race Conditions

The system handles high concurrency through:

### 1. Atomic Database Operations
```sql
-- Atomic ticket reservation
UPDATE events 
SET tickets_sold = tickets_sold + $2 
WHERE id = $1 AND (tickets_sold + $2) <= capacity
RETURNING tickets_sold, capacity;
```

### 2. Optimistic Locking
- Uses PostgreSQL's serializable isolation level
- Retries on serialization failures with exponential backoff
- Idempotency keys prevent duplicate operations

### 3. Seat-Level Locking
```sql
-- Lock specific seats for booking
SELECT * FROM seats 
WHERE id = ANY($1) AND status = 'available' 
FOR UPDATE;
```

### 4. Rate Limiting
- Redis-based sliding window rate limiting
- Different limits for different endpoints
- Configurable per-user and per-IP limits

## 📊 Monitoring & Observability

### Metrics
- Prometheus metrics at `/metrics`
- Booking rates, error rates, response times
- Database connection pool metrics
- Redis operation metrics

### Logging
- Structured JSON logging
- Request tracing with unique request IDs
- Error tracking with stack traces
- Performance metrics

### Health Checks
- `/health` - Basic health check
- `/ready` - Readiness probe (database connectivity)
- `/live` - Liveness probe

## 🧪 Testing

### Unit Tests
```bash
go test ./...
```

### Integration Tests
```bash
go test -tags=integration ./...
```

### Load Testing
```bash
# Install k6
curl https://github.com/grafana/k6/releases/download/v0.45.0/k6-v0.45.0-linux-amd64.tar.gz -L | tar xvz --strip-components 1

# Run load tests
k6 run tests/load/booking-load-test.js
```

## 🚀 Deployment

### Docker Deployment

```bash
# Build image
docker build -t evently-api .

# Run with environment variables
docker run -p 8080:8080 \
  -e DB_HOST=your-db-host \
  -e DB_PASSWORD=your-db-password \
  -e REDIS_HOST=your-redis-host \
  -e JWT_SECRET=your-jwt-secret \
  evently-api
```

### Production Considerations

1. **Database**: Use CockroachDB for multi-region deployment
2. **Redis**: Use Redis Cluster for high availability
3. **Load Balancing**: Use a load balancer with health checks
4. **Monitoring**: Set up Prometheus and Grafana
5. **Logging**: Use centralized logging (ELK stack)
6. **Security**: Use HTTPS, secure JWT secrets, and database credentials

## 🔒 Security

- JWT-based authentication with secure secrets
- Rate limiting to prevent abuse
- Input validation and sanitization
- SQL injection prevention through parameterized queries
- CORS configuration for cross-origin requests
- Request ID tracking for audit trails

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

For support and questions:
- Create an issue in the repository
- Check the API documentation
- Review the troubleshooting guide

## 🎯 Roadmap

- [ ] Payment integration (Stripe, PayPal)
- [ ] Real-time notifications (WebSocket)
- [ ] Mobile app API optimizations
- [ ] Advanced analytics dashboard
- [ ] Multi-language support
- [ ] Event recommendations
- [ ] Social features (sharing, reviews)
