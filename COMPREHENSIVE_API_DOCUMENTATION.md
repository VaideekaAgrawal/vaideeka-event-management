

## API Endpoints

### Public Endpoints

#### Health & Monitoring
```http
GET /health                    # Health check
GET /ready                     # Readiness probe
GET /live                      # Liveness probe
GET /metrics                   # Prometheus metrics
```

#### Events (Public)
```http
GET /api/v1/events                    # List all events (paginated)
GET /api/v1/events/:id               # Get event details
GET /api/v1/events/:id/capacity      # Get event capacity
GET /api/v1/events/:id/seats         # Get available seats
GET /api/v1/organizers/:id/events    # Get events by organizer
```

### Protected Endpoints (Require Authentication)

#### User Management
```http
GET    /api/v1/users/:id             # Get user profile
PUT    /api/v1/users/:id             # Update user profile
DELETE /api/v1/users/:id             # Delete user account
```

#### Bookings
```http
POST   /api/v1/events/:id/book       # Create booking (rate limited)
GET    /api/v1/bookings/:id          # Get booking details
POST   /api/v1/bookings/:id/cancel   # Cancel booking
GET    /api/v1/users/:id/bookings    # Get user's bookings (paginated)
```

#### Waitlist
```http
POST   /api/v1/events/:id/waitlist           # Join waitlist
DELETE /api/v1/events/:id/waitlist           # Leave waitlist
GET    /api/v1/events/:id/waitlist/status    # Check waitlist status
```

#### Analytics
```http
GET /api/v1/analytics                        # General analytics
GET /api/v1/analytics/popular-events         # Most popular events
GET /api/v1/analytics/revenue                # Revenue analytics
GET /api/v1/events/:id/analytics             # Event-specific analytics
GET /api/v1/events/:id/bookings              # Event bookings
GET /api/v1/bookings/:id/audit               # Booking audit trail
GET /api/v1/events/:id/audit                 # Event audit trail
```

### Admin Endpoints

#### Event Management
```http
GET    /api/v1/admin/events          # List all events
POST   /api/v1/admin/events          # Create new event
PUT    /api/v1/admin/events/:id      # Update event
DELETE /api/v1/admin/events/:id      # Delete event
```

#### User Management
```http
GET /api/v1/admin/users              # List all users
```

#### Waitlist Management
```http
GET /api/v1/admin/events/:id/waitlist # Get event waitlist
```

### Authentication
```http
POST /api/v1/auth/register           # User registration
```

### Testing
```http
GET /api/v1/test/token               # Generate test JWT token
```
