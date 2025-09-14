package domain
import (
	"errors"
	"fmt"
)
var (
	ErrNotFound                = errors.New("resource not found")
	ErrInvalidInput            = errors.New("invalid input")
	ErrUnauthorized            = errors.New("unauthorized")
	ErrForbidden               = errors.New("forbidden")
	ErrConflict                = errors.New("conflict")
	ErrTooManyRequests         = errors.New("too many requests")
	ErrInternalServer          = errors.New("internal server error")
	ErrEventSoldOut            = errors.New("event sold out")
	ErrSeatNotAvailable        = errors.New("seat not available")
	ErrBookingNotFound         = errors.New("booking not found")
	ErrBookingAlreadyCancelled = errors.New("booking already cancelled")
	ErrInvalidBookingQuantity  = errors.New("invalid booking quantity")
	ErrEventCapacityExceeded   = errors.New("event capacity exceeded")
	ErrDuplicateBooking        = errors.New("duplicate booking")
	ErrReservationExpired      = errors.New("reservation expired")
	ErrInvalidSeatSelection    = errors.New("invalid seat selection")
)
type BookingError struct {
	Code    string
	Message string
	Details map[string]interface{}
}
func (e *BookingError) Error() string {
	return e.Message
}
func NewBookingError(code, message string, details map[string]interface{}) *BookingError {
	return &BookingError{
		Code:    code,
		Message: message,
		Details: details,
	}
}
type EventSoldOutError struct {
	EventID    string
	Requested  int
	Available  int
	Waitlisted bool
}
func (e *EventSoldOutError) Error() string {
	return fmt.Sprintf("event %s sold out: requested %d, available %d", e.EventID, e.Requested, e.Available)
}
type SeatNotAvailableError struct {
	SeatID  string
	SeatLabel string
	Status  SeatStatus
}
func (e *SeatNotAvailableError) Error() string {
	return fmt.Sprintf("seat %s (%s) is not available, status: %s", e.SeatID, e.SeatLabel, e.Status)
}
type ValidationError struct {
	Field   string
	Message string
	Value   interface{}
}
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}
type ConcurrencyError struct {
	Operation string
	Retries   int
	LastError error
}
func (e *ConcurrencyError) Error() string {
	return fmt.Sprintf("concurrency error in %s after %d retries: %v", e.Operation, e.Retries, e.LastError)
}
const (
	ErrorCodeNotFound           = "NOT_FOUND"
	ErrorCodeInvalidInput       = "INVALID_INPUT"
	ErrorCodeUnauthorized       = "UNAUTHORIZED"
	ErrorCodeForbidden          = "FORBIDDEN"
	ErrorCodeConflict           = "CONFLICT"
	ErrorCodeTooManyRequests    = "TOO_MANY_REQUESTS"
	ErrorCodeInternalServer     = "INTERNAL_SERVER_ERROR"
	ErrorCodeEventSoldOut       = "EVENT_SOLD_OUT"
	ErrorCodeSeatNotAvailable   = "SEAT_NOT_AVAILABLE"
	ErrorCodeBookingNotFound    = "BOOKING_NOT_FOUND"
	ErrorCodeBookingCancelled   = "BOOKING_ALREADY_CANCELLED"
	ErrorCodeInvalidQuantity    = "INVALID_BOOKING_QUANTITY"
	ErrorCodeCapacityExceeded   = "EVENT_CAPACITY_EXCEEDED"
	ErrorCodeDuplicateBooking   = "DUPLICATE_BOOKING"
	ErrorCodeReservationExpired = "RESERVATION_EXPIRED"
	ErrorCodeInvalidSeatSelection = "INVALID_SEAT_SELECTION"
)
func GetHTTPStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrInvalidInput):
		return 400
	case errors.Is(err, ErrUnauthorized):
		return 401
	case errors.Is(err, ErrForbidden):
		return 403
	case errors.Is(err, ErrConflict):
		return 409
	case errors.Is(err, ErrTooManyRequests):
		return 429
	case errors.Is(err, ErrEventSoldOut):
		return 409
	case errors.Is(err, ErrSeatNotAvailable):
		return 409
	case errors.Is(err, ErrBookingNotFound):
		return 404
	case errors.Is(err, ErrBookingAlreadyCancelled):
		return 400
	case errors.Is(err, ErrInvalidBookingQuantity):
		return 400
	case errors.Is(err, ErrEventCapacityExceeded):
		return 409
	case errors.Is(err, ErrDuplicateBooking):
		return 409
	case errors.Is(err, ErrReservationExpired):
		return 410
	case errors.Is(err, ErrInvalidSeatSelection):
		return 400
	default:
		return 500
	}
}
func GetErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrNotFound):
		return ErrorCodeNotFound
	case errors.Is(err, ErrInvalidInput):
		return ErrorCodeInvalidInput
	case errors.Is(err, ErrUnauthorized):
		return ErrorCodeUnauthorized
	case errors.Is(err, ErrForbidden):
		return ErrorCodeForbidden
	case errors.Is(err, ErrConflict):
		return ErrorCodeConflict
	case errors.Is(err, ErrTooManyRequests):
		return ErrorCodeTooManyRequests
	case errors.Is(err, ErrInternalServer):
		return ErrorCodeInternalServer
	case errors.Is(err, ErrEventSoldOut):
		return ErrorCodeEventSoldOut
	case errors.Is(err, ErrSeatNotAvailable):
		return ErrorCodeSeatNotAvailable
	case errors.Is(err, ErrBookingNotFound):
		return ErrorCodeBookingNotFound
	case errors.Is(err, ErrBookingAlreadyCancelled):
		return ErrorCodeBookingCancelled
	case errors.Is(err, ErrInvalidBookingQuantity):
		return ErrorCodeInvalidQuantity
	case errors.Is(err, ErrEventCapacityExceeded):
		return ErrorCodeCapacityExceeded
	case errors.Is(err, ErrDuplicateBooking):
		return ErrorCodeDuplicateBooking
	case errors.Is(err, ErrReservationExpired):
		return ErrorCodeReservationExpired
	case errors.Is(err, ErrInvalidSeatSelection):
		return ErrorCodeInvalidSeatSelection
	default:
		return ErrorCodeInternalServer
	}
}
