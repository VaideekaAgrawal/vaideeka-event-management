package repositories
import (
	"context"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type seatBookingRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewSeatBookingRepository(db *infrastructure.Database, logger *logrus.Logger) domain.SeatBookingRepository {
	return &seatBookingRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createSeatBookingQuery = `
		INSERT INTO seat_bookings (id, booking_id, seat_id, created_at)
		VALUES ($1, $2, $3, $4)`
	getSeatBookingsByBookingIDQuery = `
		SELECT sb.id, sb.booking_id, sb.seat_id, sb.created_at,
		       s.id, s.event_id, s.seat_label, s.section, s.row_label, s.status, s.created_at
		FROM seat_bookings sb
		JOIN seats s ON sb.seat_id = s.id
		WHERE sb.booking_id = $1
		ORDER BY s.section, s.row_label, s.seat_label`
	deleteSeatBookingsByBookingIDQuery = `
		DELETE FROM seat_bookings
		WHERE booking_id = $1`
)
func (r *seatBookingRepository) Create(ctx context.Context, seatBooking *domain.SeatBooking) error {
	seatBooking.ID = uuid.New()
	seatBooking.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createSeatBookingQuery,
		seatBooking.ID, seatBooking.BookingID, seatBooking.SeatID, seatBooking.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create seat booking: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"seat_booking_id": seatBooking.ID,
		"booking_id":      seatBooking.BookingID,
		"seat_id":         seatBooking.SeatID,
	}).Info("Seat booking created successfully")
	return nil
}
func (r *seatBookingRepository) CreateBatch(ctx context.Context, seatBookings []domain.SeatBooking) error {
	if len(seatBookings) == 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	for i := range seatBookings {
		seatBookings[i].ID = uuid.New()
		seatBookings[i].CreatedAt = time.Now()
		_, err := tx.Exec(ctx, createSeatBookingQuery,
			seatBookings[i].ID, seatBookings[i].BookingID, seatBookings[i].SeatID, seatBookings[i].CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to create seat booking %d in batch: %w", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	r.logger.WithField("count", len(seatBookings)).Info("Seat bookings created in batch successfully")
	return nil
}
func (r *seatBookingRepository) GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]domain.SeatBooking, error) {
	rows, err := r.db.GetPool().Query(ctx, getSeatBookingsByBookingIDQuery, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seat bookings by booking ID: %w", err)
	}
	defer rows.Close()
	var seatBookings []domain.SeatBooking
	for rows.Next() {
		var seatBooking domain.SeatBooking
		var seat domain.Seat
		err := rows.Scan(
			&seatBooking.ID, &seatBooking.BookingID, &seatBooking.SeatID, &seatBooking.CreatedAt,
			&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan seat booking: %w", err)
		}
		seatBooking.Seat = &seat
		seatBookings = append(seatBookings, seatBooking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate seat bookings: %w", err)
	}
	return seatBookings, nil
}
func (r *seatBookingRepository) DeleteByBookingID(ctx context.Context, bookingID uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteSeatBookingsByBookingIDQuery, bookingID)
	if err != nil {
		return fmt.Errorf("failed to delete seat bookings by booking ID: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"booking_id":      bookingID,
		"deleted_count":   result.RowsAffected(),
	}).Info("Seat bookings deleted by booking ID successfully")
	return nil
}
func (r *seatBookingRepository) CreateBatchWithTransaction(ctx context.Context, tx *infrastructure.Transaction, seatBookings []domain.SeatBooking) error {
	if len(seatBookings) == 0 {
		return nil
	}
	for i := range seatBookings {
		seatBookings[i].ID = uuid.New()
		seatBookings[i].CreatedAt = time.Now()
		_, err := tx.Exec(ctx, createSeatBookingQuery,
			seatBookings[i].ID, seatBookings[i].BookingID, seatBookings[i].SeatID, seatBookings[i].CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to create seat booking %d in transaction: %w", i, err)
		}
	}
	return nil
}
func (r *seatBookingRepository) UpdateStatusBatchWithTransaction(ctx context.Context, tx *infrastructure.Transaction, seatBookings []domain.SeatBooking, status domain.BookingStatus) error {
	if len(seatBookings) == 0 {
		return nil
	}
	seatIDs := make([]uuid.UUID, len(seatBookings))
	for i, sb := range seatBookings {
		seatIDs[i] = sb.SeatID
	}
	var newSeatStatus domain.SeatStatus
	switch status {
	case domain.BookingStatusActive:
		newSeatStatus = domain.SeatStatusSold
	case domain.BookingStatusCancelled, domain.BookingStatusRefunded:
		newSeatStatus = domain.SeatStatusAvailable
	default:
		return fmt.Errorf("unknown booking status: %s", status)
	}
	result, err := tx.Exec(ctx, `
		UPDATE seats
		SET status = $2
		WHERE id = ANY($1)`,
		seatIDs, newSeatStatus)
	if err != nil {
		return fmt.Errorf("failed to update seat statuses in transaction: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"seat_count":   len(seatIDs),
		"new_status":   newSeatStatus,
		"updated":      result.RowsAffected(),
	}).Info("Seat statuses updated in transaction successfully")
	return nil
}
