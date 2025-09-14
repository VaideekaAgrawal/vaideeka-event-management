# Evently Backend - CockroachDB Setup Guide

## 🎉 Your CockroachDB is Ready!

Your Evently backend has been successfully configured to use CockroachDB. Here's what has been set up:

### ✅ Database Configuration
- **Host**: `vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud`
- **Port**: `26257`
- **Database**: `defaultdb`
- **User**: `admin_evently`
- **SSL**: Enabled with certificate verification

### ✅ Tables Created
- ✅ `users` - User management
- ✅ `events` - Event information
- ✅ `seats` - Seat management for seated events
- ✅ `bookings` - Ticket bookings
- ✅ `seat_bookings` - Seat-specific bookings
- ✅ `waitlist` - Waitlist management
- ✅ `reservations` - Temporary reservations
- ✅ `booking_audit` - Audit trail
- ✅ `event_daily_agg` - Analytics aggregation

### ✅ Sample Data
- **3 Users**: Including organizers and regular users
- **3 Events**: Tech Conference, Music Festival, Go Workshop
- **80 Seats**: For seated events

## 🚀 Quick Start

### 1. Start Redis (Optional but Recommended)
```bash
./scripts/start-redis.sh
```

### 2. Start the Evently Backend
```bash
./scripts/start-cockroach.sh
```

The API will be available at: `http://localhost:8080`

## 📋 API Endpoints

### Health Check
```bash
curl http://localhost:8080/health
```

### List Events
```bash
curl http://localhost:8080/api/v1/events
```

### Get Event Details
```bash
curl http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440000
```

### Get Event Capacity
```bash
curl http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440000/capacity
```

## 🔧 Configuration Files

### Production Configuration
The production configuration is saved in `config-production.yaml` with your CockroachDB credentials.

### Environment Variables
You can also set these environment variables:
```bash
export DB_HOST="vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud"
export DB_PORT="26257"
export DB_USER="admin_evently"
export DB_PASSWORD="buehwmWbs84ALSkVsDt-tg"
export DB_NAME="defaultdb"
export JWT_SECRET="evently-jwt-secret-key-change-in-production"
```

## 🧪 Test the API

### 1. Check Health
```bash
curl -s http://localhost:8080/health | jq
```

### 2. List Events
```bash
curl -s http://localhost:8080/api/v1/events | jq
```

### 3. Get Event Capacity
```bash
curl -s http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440000/capacity | jq
```

### 4. Get Available Seats (for seated events)
```bash
curl -s http://localhost:8080/api/v1/events/660e8400-e29b-41d4-a716-446655440001/seats | jq
```

## 📊 Sample Events Created

1. **Tech Conference 2024**
   - ID: `660e8400-e29b-41d4-a716-446655440000`
   - Capacity: 500 (General Admission)
   - Price: ₹50

2. **Music Festival 2024**
   - ID: `660e8400-e29b-41d4-a716-446655440001`
   - Capacity: 1000 (Seated Event)
   - Price: ₹75

3. **Workshop: Go Programming**
   - ID: `660e8400-e29b-41d4-a716-446655440002`
   - Capacity: 30 (Seated Event)
   - Price: ₹25

## 🔐 Authentication

To test booking endpoints, you'll need JWT authentication. The current setup includes:
- JWT Secret: `evently-jwt-secret-key-change-in-production`
- Token Expiration: 24 hours

For production, change the JWT secret in your configuration.

## 🐳 Docker Deployment (Optional)

If you prefer Docker deployment:

```bash
# Build the application
docker build -t evently-api .

# Run with environment variables
docker run -p 8080:8080 \
  -e DB_HOST=vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud \
  -e DB_PORT=26257 \
  -e DB_USER=admin_evently \
  -e DB_PASSWORD=buehwmWbs84ALSkVsDt-tg \
  -e DB_NAME=defaultdb \
  -e JWT_SECRET=evently-jwt-secret-key-change-in-production \
  evently-api
```

## 📈 Monitoring

### Health Endpoints
- `/health` - Basic health check
- `/ready` - Readiness probe (checks database connectivity)
- `/live` - Liveness probe

### Metrics
- `/metrics` - Prometheus metrics

## 🔄 Background Workers

The application includes background workers for:
- Waitlist processing
- Analytics aggregation
- Reservation cleanup
- Email/SMS notifications

To run workers separately:
```bash
go run cmd/worker/main.go
```

## 🚨 Important Notes

1. **SSL Certificates**: CockroachDB requires SSL verification. The connection is configured with `sslmode=verify-full`.

2. **Rate Limiting**: Requires Redis. Without Redis, the application will work but without rate limiting and caching.

3. **IP Whitelisting**: Make sure your IP address is whitelisted in your CockroachDB cluster.

4. **Security**: Change the JWT secret for production use.

## 🆘 Troubleshooting

### Connection Issues
- Verify your IP is whitelisted in CockroachDB
- Check SSL certificate configuration
- Ensure network connectivity to `vaideeka-evently-15912.j77.aws-ap-south-1.cockroachlabs.cloud:26257`

### Redis Issues
- Redis is optional but recommended for full functionality
- Use `./scripts/start-redis.sh` to start Redis with Docker

### Performance
- CockroachDB is optimized for high concurrency
- Connection pooling is configured (5-20 connections)
- Background workers handle heavy operations

## 🎯 Next Steps

1. **Start the application**: `./scripts/start-cockroach.sh`
2. **Test the API**: Use the curl commands above
3. **Implement frontend**: Connect your frontend to `http://localhost:8080`
4. **Deploy to production**: Use the Docker configuration or deploy to your preferred platform
5. **Monitor**: Set up monitoring for the health endpoints and metrics

Your Evently backend is now ready for production use with CockroachDB! 🚀
