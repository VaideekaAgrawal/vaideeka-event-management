package domain
import (
	"context"
	"time"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
)
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req PaginationRequest) (*PaginatedResponse[User], error)
}
type EventRepository interface {
	Create(ctx context.Context, event *Event) error
	GetByID(ctx context.Context, id uuid.UUID) (*Event, error)
	Update(ctx context.Context, event *Event) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req EventListRequest) (*PaginatedResponse[Event], error)
	GetByOrganizer(ctx context.Context, organizerID uuid.UUID, req PaginationRequest) (*PaginatedResponse[Event], error)
	IncrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) (int, int, error)
	DecrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) error
}
type EventListRequest struct {
	PaginationRequest
	From     *time.Time `form:"from"`
	To       *time.Time `form:"to"`
	IsSeated *bool      `form:"is_seated"`
}
type SeatRepository interface {
	Create(ctx context.Context, seat *Seat) error
	CreateBatch(ctx context.Context, seats []Seat) error
	GetByID(ctx context.Context, id uuid.UUID) (*Seat, error)
	GetByEventID(ctx context.Context, eventID uuid.UUID) ([]Seat, error)
	GetAvailableSeats(ctx context.Context, eventID uuid.UUID) ([]Seat, error)
	GetSeatsByIDs(ctx context.Context, seatIDs []uuid.UUID) ([]Seat, error)
	UpdateStatus(ctx context.Context, seatID uuid.UUID, status SeatStatus) error
	UpdateStatusBatch(ctx context.Context, seatIDs []uuid.UUID, status SeatStatus) error
	LockSeats(ctx context.Context, seatIDs []uuid.UUID) ([]Seat, error)
	DeleteByEventID(ctx context.Context, eventID uuid.UUID) error
}
type BookingRepository interface {
	Create(ctx context.Context, booking *Booking) error
	GetByID(ctx context.Context, id uuid.UUID) (*Booking, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, req PaginationRequest) (*PaginatedResponse[Booking], error)
	GetByEventID(ctx context.Context, eventID uuid.UUID, req PaginationRequest) (*PaginatedResponse[Booking], error)
	GetByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*Booking, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status BookingStatus) error
	GetByIdempotencyKey(ctx context.Context, key string) (*Booking, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CreateWithTransaction(ctx context.Context, booking *Booking, seatBookings []SeatBooking) error
	UpdateStatusWithTransaction(ctx context.Context, id uuid.UUID, status BookingStatus, seatBookings []SeatBooking) error
}
type SeatBookingRepository interface {
	Create(ctx context.Context, seatBooking *SeatBooking) error
	CreateBatch(ctx context.Context, seatBookings []SeatBooking) error
	CreateBatchWithTransaction(ctx context.Context, tx *infrastructure.Transaction, seatBookings []SeatBooking) error
	UpdateStatusBatchWithTransaction(ctx context.Context, tx *infrastructure.Transaction, seatBookings []SeatBooking, status BookingStatus) error
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]SeatBooking, error)
	DeleteByBookingID(ctx context.Context, bookingID uuid.UUID) error
}
type WaitlistRepository interface {
	Create(ctx context.Context, entry *WaitlistEntry) error
	GetByEventID(ctx context.Context, eventID uuid.UUID, req PaginationRequest) (*PaginatedResponse[WaitlistEntry], error)
	GetByUserAndEvent(ctx context.Context, userID, eventID uuid.UUID) (*WaitlistEntry, error)
	GetOldestEntries(ctx context.Context, eventID uuid.UUID, limit int) ([]WaitlistEntry, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) error
}
type ReservationRepository interface {
	Create(ctx context.Context, reservation *Reservation) error
	GetByID(ctx context.Context, id uuid.UUID) (*Reservation, error)
	GetExpired(ctx context.Context, before time.Time) ([]Reservation, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteExpired(ctx context.Context, before time.Time) error
}
type BookingAuditRepository interface {
	Create(ctx context.Context, audit *BookingAudit) error
	GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]BookingAudit, error)
	GetByEventID(ctx context.Context, eventID uuid.UUID, req PaginationRequest) (*PaginatedResponse[BookingAudit], error)
}
type EventDailyAggRepository interface {
	Create(ctx context.Context, agg *EventDailyAgg) error
	Update(ctx context.Context, agg *EventDailyAgg) error
	GetByEventAndDay(ctx context.Context, eventID uuid.UUID, day time.Time) (*EventDailyAgg, error)
	GetByEventRange(ctx context.Context, eventID uuid.UUID, from, to time.Time) ([]EventDailyAgg, error)
	GetAnalytics(ctx context.Context, from, to time.Time) (*AnalyticsResponse, error)
}

type EventTemplateRepository interface {
	Create(ctx context.Context, template *EventTemplate) error
	GetByID(ctx context.Context, id uuid.UUID) (*EventTemplate, error)
	List(ctx context.Context, pagination PaginationRequest, category string, isPublic bool) (*PaginatedResponse[EventTemplate], error)
	Update(ctx context.Context, template *EventTemplate) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type ExportJobRepository interface {
	Create(ctx context.Context, job *ExportJob) error
	GetByID(ctx context.Context, id uuid.UUID) (*ExportJob, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, pagination PaginationRequest) ([]ExportJob, int64, error)
	Update(ctx context.Context, job *ExportJob) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, auditLog *AuditLog) error
	List(ctx context.Context, pagination PaginationRequest, resourceType string, userID *uuid.UUID) ([]AuditLog, int64, error)
}
type TransactionManager interface {
	Begin(ctx context.Context) (Transaction, error)
}
type Transaction interface {
	Commit() error
	Rollback() error
	UserRepository() UserRepository
	EventRepository() EventRepository
	SeatRepository() SeatRepository
	BookingRepository() BookingRepository
	SeatBookingRepository() SeatBookingRepository
	WaitlistRepository() WaitlistRepository
	ReservationRepository() ReservationRepository
	BookingAuditRepository() BookingAuditRepository
	EventDailyAggRepository() EventDailyAggRepository
}
type UnitOfWork interface {
	Begin(ctx context.Context) (UnitOfWorkTransaction, error)
}
type UnitOfWorkTransaction interface {
	Transaction
	Complete() error
	Rollback() error
}
