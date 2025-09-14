package domain
import (
	"time"
	"github.com/google/uuid"
)
type User struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	Email     string          `json:"email" db:"email" validate:"required,email"`
	Name      string          `json:"name" db:"name" validate:"required"`
	Phone     string          `json:"phone,omitempty" db:"phone"`
	Role      UserRole        `json:"role" db:"role"`
	Status    UserStatus      `json:"status" db:"status"`
	Metadata  map[string]any  `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty" db:"updated_at"`
}

type UserRole string

const (
	UserRoleAdmin      UserRole = "admin"
	UserRoleOrganizer  UserRole = "organizer"
	UserRoleUser       UserRole = "user"
	UserRoleModerator  UserRole = "moderator"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusBanned    UserStatus = "banned"
)
type Event struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	OrganizerID *uuid.UUID      `json:"organizer_id,omitempty" db:"organizer_id"`
	Name        string          `json:"name" db:"name" validate:"required"`
	Venue       string          `json:"venue" db:"venue"`
	Address     string          `json:"address" db:"address"`
	StartTime   *time.Time      `json:"start_time" db:"start_time"`
	EndTime     *time.Time      `json:"end_time" db:"end_time"`
	Capacity    int             `json:"capacity" db:"capacity" validate:"required,min=1"`
	TicketsSold int             `json:"tickets_sold" db:"tickets_sold"`
	IsSeated    bool            `json:"is_seated" db:"is_seated"`
	Metadata    map[string]any  `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	SeatsLeft   int             `json:"seats_left,omitempty"`
	Seats       []Seat          `json:"seats,omitempty"`
}
type Seat struct {
	ID        uuid.UUID `json:"id" db:"id"`
	EventID   uuid.UUID `json:"event_id" db:"event_id"`
	SeatLabel string    `json:"seat_label" db:"seat_label"`
	Section   string    `json:"section,omitempty" db:"section"`
	RowLabel  string    `json:"row_label,omitempty" db:"row_label"`
	Status    SeatStatus `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
type SeatStatus string
const (
	SeatStatusAvailable SeatStatus = "available"
	SeatStatusReserved  SeatStatus = "reserved"
	SeatStatusSold      SeatStatus = "sold"
)
type Booking struct {
	ID              uuid.UUID     `json:"id" db:"id"`
	UserID          uuid.UUID     `json:"user_id" db:"user_id"`
	EventID         uuid.UUID     `json:"event_id" db:"event_id"`
	Quantity        int           `json:"qty" db:"qty" validate:"required,min=1"`
	Status          BookingStatus `json:"status" db:"status"`
	PriceCents      int           `json:"price_cents" db:"price_cents"`
	Currency        string        `json:"currency" db:"currency"`
	IdempotencyKey  *string       `json:"idempotency_key,omitempty" db:"idempotency_key"`
	Comment         string        `json:"comment,omitempty" db:"comment"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	User            *User         `json:"user,omitempty"`
	Event           *Event        `json:"event,omitempty"`
	SeatBookings    []SeatBooking `json:"seat_bookings,omitempty"`
}
type BookingStatus string
const (
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusRefunded  BookingStatus = "refunded"
)
type SeatBooking struct {
	ID        uuid.UUID `json:"id" db:"id"`
	BookingID uuid.UUID `json:"booking_id" db:"booking_id"`
	SeatID    uuid.UUID `json:"seat_id" db:"seat_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Seat *Seat `json:"seat,omitempty"`
}
type WaitlistEntry struct {
	ID           uuid.UUID `json:"id" db:"id"`
	EventID      uuid.UUID `json:"event_id" db:"event_id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	RequestedQty int       `json:"requested_qty" db:"requested_qty"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	User  *User  `json:"user,omitempty"`
	Event *Event `json:"event,omitempty"`
}
type Reservation struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	EventID   uuid.UUID `json:"event_id" db:"event_id"`
	Quantity  int       `json:"qty" db:"qty"`
	SeatIDs   []uuid.UUID `json:"seat_ids,omitempty" db:"seat_ids"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
type BookingAudit struct {
	ID        uuid.UUID      `json:"id" db:"id"`
	BookingID *uuid.UUID     `json:"booking_id,omitempty" db:"booking_id"`
	EventID   *uuid.UUID     `json:"event_id,omitempty" db:"event_id"`
	UserID    *uuid.UUID     `json:"user_id,omitempty" db:"user_id"`
	Action    AuditAction    `json:"action" db:"action"`
	Payload   map[string]any `json:"payload,omitempty" db:"payload"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}
type AuditAction string
const (
	AuditActionCreated    AuditAction = "created"
	AuditActionCancelled  AuditAction = "cancelled"
	AuditActionUpdated    AuditAction = "updated"
)
type EventDailyAgg struct {
	EventID            uuid.UUID `json:"event_id" db:"event_id"`
	Day                time.Time `json:"day" db:"day"`
	TotalBookings      int       `json:"total_bookings" db:"total_bookings"`
	TotalCancellations int       `json:"total_cancellations" db:"total_cancellations"`
	NetTickets         int       `json:"net_tickets" db:"net_tickets"`
	RevenueCents       int64     `json:"revenue_cents" db:"revenue_cents"`
}
type BookingRequest struct {
	Quantity        int          `json:"qty" validate:"required,min=1"`
	IdempotencyKey  string       `json:"idempotency_key" validate:"required"`
	SeatIDs         []uuid.UUID  `json:"seat_ids,omitempty"`
	Comment         string       `json:"comment,omitempty"`
}
type CancelBookingRequest struct {
	Comment string `json:"comment,omitempty"`
}
type CreateEventRequest struct {
	Name      string     `json:"name" validate:"required"`
	Venue     string     `json:"venue"`
	Address   string     `json:"address"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	Capacity  int        `json:"capacity" validate:"required,min=1"`
	IsSeated  bool       `json:"is_seated"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
type UpdateEventRequest struct {
	Name      *string    `json:"name,omitempty"`
	Venue     *string    `json:"venue,omitempty"`
	Address   *string    `json:"address,omitempty"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	Capacity  *int       `json:"capacity,omitempty" validate:"omitempty,min=1"`
	IsSeated  *bool      `json:"is_seated,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
type WaitlistRequest struct {
	RequestedQty int `json:"requested_qty" validate:"required,min=1"`
}
type PaginationRequest struct {
	Page     int `json:"page" form:"page" validate:"min=1"`
	PageSize int `json:"page_size" form:"page_size" validate:"min=1,max=100"`
}
type PaginatedResponse[T any] struct {
	Data       []T   `json:"data"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Code    string                 `json:"code,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}
type AnalyticsResponse struct {
	TotalBookings       int64   `json:"total_bookings"`
	TotalRevenue        int64   `json:"total_revenue_cents"`
	AverageBookingValue int64   `json:"average_booking_value_cents"`
	CapacityUtilization float64 `json:"capacity_utilization"`
	MostPopularEvents   []Event `json:"most_popular_events"`
}

// Event Template Models
type EventTemplate struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	Name        string          `json:"name" db:"name" validate:"required"`
	Description string          `json:"description,omitempty" db:"description"`
	Category    string          `json:"category,omitempty" db:"category"`
	DefaultData map[string]any  `json:"default_data" db:"default_data"`
	CreatedBy   uuid.UUID       `json:"created_by" db:"created_by"`
	IsPublic    bool            `json:"is_public" db:"is_public"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   *time.Time      `json:"updated_at,omitempty" db:"updated_at"`
}

type CreateEventTemplateRequest struct {
	Name        string         `json:"name" validate:"required"`
	Description string         `json:"description,omitempty"`
	Category    string         `json:"category,omitempty"`
	DefaultData map[string]any `json:"default_data"`
	IsPublic    bool           `json:"is_public"`
}

// Bulk Operations Models
type BulkEventOperation struct {
	Operation string   `json:"operation" validate:"required,oneof=update delete"`
	EventIDs  []string `json:"event_ids" validate:"required,min=1"`
	Data      map[string]any `json:"data,omitempty"`
}

type BulkUserOperation struct {
	Operation string   `json:"operation" validate:"required,oneof=update delete suspend activate"`
	UserIDs   []string `json:"user_ids" validate:"required,min=1"`
	Data      map[string]any `json:"data,omitempty"`
}

type BulkOperationResponse struct {
	SuccessCount int      `json:"success_count"`
	FailureCount int      `json:"failure_count"`
	Errors       []string `json:"errors,omitempty"`
	Results      []BulkOperationResult `json:"results,omitempty"`
}

type BulkOperationResult struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// Advanced Analytics Models
type AdvancedAnalyticsRequest struct {
	StartDate    *time.Time `json:"start_date" form:"start_date"`
	EndDate      *time.Time `json:"end_date" form:"end_date"`
	EventID      *string    `json:"event_id" form:"event_id"`
	Category     string     `json:"category" form:"category"`
	GroupBy      string     `json:"group_by" form:"group_by"` // day, week, month, event
	IncludeMetrics []string `json:"include_metrics" form:"include_metrics"`
}

type AdvancedAnalyticsResponse struct {
	Period       string                    `json:"period"`
	Metrics      map[string]interface{}    `json:"metrics"`
	Trends       []TrendData               `json:"trends"`
	TopEvents    []EventAnalytics          `json:"top_events"`
	UserInsights UserInsights              `json:"user_insights"`
}

type TrendData struct {
	Date  time.Time     `json:"date"`
	Value float64       `json:"value"`
	Label string        `json:"label"`
	Data  map[string]interface{} `json:"data"`
}

type EventAnalytics struct {
	EventID             string  `json:"event_id"`
	EventName           string  `json:"event_name"`
	TotalBookings       int     `json:"total_bookings"`
	TotalRevenue        int64   `json:"total_revenue_cents"`
	ConversionRate      float64 `json:"conversion_rate"`
	AverageBookingValue int64   `json:"average_booking_value_cents"`
}

type UserInsights struct {
	NewUsers       int     `json:"new_users"`
	ActiveUsers    int     `json:"active_users"`
	RetentionRate  float64 `json:"retention_rate"`
	UserSegments   map[string]int `json:"user_segments"`
}

// Data Export Models
type ExportRequest struct {
	DataType    string    `json:"data_type" validate:"required,oneof=events users bookings analytics"`
	Format      string    `json:"format" validate:"required,oneof=csv json excel"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Filters     map[string]any `json:"filters"`
	IncludeFields []string `json:"include_fields"`
}

type ExportResponse struct {
	ExportID    string    `json:"export_id"`
	Status      string    `json:"status"`
	DownloadURL string    `json:"download_url,omitempty"`
	ExpiresAt   time.Time `json:"expires_at"`
	FileSize    int64     `json:"file_size,omitempty"`
}

type ExportJob struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	UserID      uuid.UUID       `json:"user_id" db:"user_id"`
	DataType    string          `json:"data_type" db:"data_type"`
	Format      string          `json:"format" db:"format"`
	Status      string          `json:"status" db:"status"`
	FilePath    string          `json:"file_path,omitempty" db:"file_path"`
	DownloadURL string          `json:"download_url,omitempty" db:"download_url"`
	Filters     map[string]any  `json:"filters,omitempty" db:"filters"`
	FileSize    int64           `json:"file_size,omitempty" db:"file_size"`
	ExpiresAt   time.Time       `json:"expires_at" db:"expires_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type AuditLog struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	UserID       *uuid.UUID      `json:"user_id,omitempty" db:"user_id"`
	Action       string          `json:"action" db:"action"`
	ResourceType string          `json:"resource_type" db:"resource_type"`
	ResourceID   *uuid.UUID      `json:"resource_id,omitempty" db:"resource_id"`
	OldValues    map[string]any  `json:"old_values,omitempty" db:"old_values"`
	NewValues    map[string]any  `json:"new_values,omitempty" db:"new_values"`
	IPAddress    string          `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent    string          `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}
