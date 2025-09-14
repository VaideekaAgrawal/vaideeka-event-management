package repositories
import (
	"context"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)
type bookingRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewBookingRepository(db *infrastructure.Database, logger *logrus.Logger) domain.BookingRepository {
	return &bookingRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createBookingQuery = `
		INSERT INTO bookings (id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	getBookingByIDQuery = `
		SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at
		FROM bookings
		WHERE id = $1`
	getBookingByIdempotencyKeyQuery = `
		SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at
		FROM bookings
		WHERE idempotency_key = $1`
	getBookingsByUserIDQuery = `
		SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	getBookingsByEventIDQuery = `
		SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at
		FROM bookings
		WHERE event_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	getBookingByEventAndUserQuery = `
		SELECT id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at
		FROM bookings
		WHERE event_id = $1 AND user_id = $2`
	updateBookingStatusQuery = `
		UPDATE bookings
		SET status = $2
		WHERE id = $1`
	deleteBookingQuery = `
		DELETE FROM bookings
		WHERE id = $1`
	countBookingsByUserQuery = `
		SELECT COUNT(*)
		FROM bookings
		WHERE user_id = $1`
	countBookingsByEventQuery = `
		SELECT COUNT(*)
		FROM bookings
		WHERE event_id = $1`
	createBookingWithTransactionQuery = `
		INSERT INTO bookings (id, user_id, event_id, qty, status, price_cents, currency, idempotency_key, comment, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`
	updateBookingStatusWithTransactionQuery = `
		UPDATE bookings
		SET status = $2
		WHERE id = $1
		RETURNING id`
)
func (r *bookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	booking.ID = uuid.New()
	booking.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createBookingQuery,
		booking.ID, booking.UserID, booking.EventID, booking.Quantity, booking.Status,
		booking.PriceCents, booking.Currency, booking.IdempotencyKey, booking.Comment, booking.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create booking: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"booking_id": booking.ID,
		"user_id":    booking.UserID,
		"event_id":   booking.EventID,
		"quantity":   booking.Quantity,
	}).Info("Booking created successfully")
	return nil
}
func (r *bookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	var booking domain.Booking
	var idempotencyKey infrastructure.NullableString
	err := r.db.GetPool().QueryRow(ctx, getBookingByIDQuery, id).Scan(
		&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity, &booking.Status,
		&booking.PriceCents, &booking.Currency, &idempotencyKey, &booking.Comment, &booking.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get booking by ID: %w", err)
	}
	if idempotencyKey.Valid {
		booking.IdempotencyKey = &idempotencyKey.String
	}
	return &booking, nil
}
func (r *bookingRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Booking, error) {
	var booking domain.Booking
	var idempotencyKey infrastructure.NullableString
	err := r.db.GetPool().QueryRow(ctx, getBookingByIdempotencyKeyQuery, key).Scan(
		&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity, &booking.Status,
		&booking.PriceCents, &booking.Currency, &idempotencyKey, &booking.Comment, &booking.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get booking by idempotency key: %w", err)
	}
	if idempotencyKey.Valid {
		booking.IdempotencyKey = &idempotencyKey.String
	}
	return &booking, nil
}
func (r *bookingRepository) GetByUserID(ctx context.Context, userID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Booking], error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	offset := infrastructure.GetOffset(req.Page, req.PageSize)
	var total int64
	err := r.db.GetPool().QueryRow(ctx, countBookingsByUserQuery, userID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count bookings by user: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, getBookingsByUserIDQuery, userID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list bookings by user: %w", err)
	}
	defer rows.Close()
	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		var idempotencyKey infrastructure.NullableString
		err := rows.Scan(
			&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity, &booking.Status,
			&booking.PriceCents, &booking.Currency, &idempotencyKey, &booking.Comment, &booking.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		if idempotencyKey.Valid {
			booking.IdempotencyKey = &idempotencyKey.String
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate bookings: %w", err)
	}
	return &domain.PaginatedResponse[domain.Booking]{
		Data:       bookings,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
func (r *bookingRepository) GetByEventID(ctx context.Context, eventID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Booking], error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	offset := infrastructure.GetOffset(req.Page, req.PageSize)
	var total int64
	err := r.db.GetPool().QueryRow(ctx, countBookingsByEventQuery, eventID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count bookings by event: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, getBookingsByEventIDQuery, eventID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list bookings by event: %w", err)
	}
	defer rows.Close()
	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		var idempotencyKey infrastructure.NullableString
		err := rows.Scan(
			&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity, &booking.Status,
			&booking.PriceCents, &booking.Currency, &idempotencyKey, &booking.Comment, &booking.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		if idempotencyKey.Valid {
			booking.IdempotencyKey = &idempotencyKey.String
		}
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate bookings: %w", err)
	}
	return &domain.PaginatedResponse[domain.Booking]{
		Data:       bookings,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
func (r *bookingRepository) GetByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*domain.Booking, error) {
	var booking domain.Booking
	var idempotencyKey infrastructure.NullableString
	err := r.db.GetPool().QueryRow(ctx, getBookingByEventAndUserQuery, eventID, userID).Scan(
		&booking.ID, &booking.UserID, &booking.EventID, &booking.Quantity, &booking.Status,
		&booking.PriceCents, &booking.Currency, &idempotencyKey, &booking.Comment, &booking.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get booking by event and user: %w", err)
	}
	if idempotencyKey.Valid {
		booking.IdempotencyKey = &idempotencyKey.String
	}
	return &booking, nil
}
func (r *bookingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	result, err := r.db.GetPool().Exec(ctx, updateBookingStatusQuery, id, status)
	if err != nil {
		return fmt.Errorf("failed to update booking status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithFields(logrus.Fields{
		"booking_id": id,
		"status":     status,
	}).Info("Booking status updated successfully")
	return nil
}
func (r *bookingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteBookingQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete booking: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithField("booking_id", id).Info("Booking deleted successfully")
	return nil
}
func (r *bookingRepository) CreateWithTransaction(ctx context.Context, booking *domain.Booking, seatBookings []domain.SeatBooking) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	booking.ID = uuid.New()
	booking.CreatedAt = time.Now()
	err = tx.QueryRow(ctx, createBookingWithTransactionQuery,
		booking.ID, booking.UserID, booking.EventID, booking.Quantity, booking.Status,
		booking.PriceCents, booking.Currency, booking.IdempotencyKey, booking.Comment, booking.CreatedAt).Scan(&booking.ID)
	if err != nil {
		return fmt.Errorf("failed to create booking in transaction: %w", err)
	}
	if len(seatBookings) > 0 {
		seatBookingRepo := NewSeatBookingRepository(r.db, r.logger)
		for i := range seatBookings {
			seatBookings[i].ID = uuid.New()
			seatBookings[i].BookingID = booking.ID
			seatBookings[i].CreatedAt = time.Now()
		}
		if err := seatBookingRepo.CreateBatchWithTransaction(ctx, tx, seatBookings); err != nil {
			return fmt.Errorf("failed to create seat bookings in transaction: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"booking_id": booking.ID,
		"user_id":    booking.UserID,
		"event_id":   booking.EventID,
		"quantity":   booking.Quantity,
	}).Info("Booking created with transaction successfully")
	return nil
}
func (r *bookingRepository) UpdateStatusWithTransaction(ctx context.Context, id uuid.UUID, status domain.BookingStatus, seatBookings []domain.SeatBooking) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	var bookingID uuid.UUID
	err = tx.QueryRow(ctx, updateBookingStatusWithTransactionQuery, id, status).Scan(&bookingID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.ErrNotFound
		}
		return fmt.Errorf("failed to update booking status in transaction: %w", err)
	}
	if len(seatBookings) > 0 {
		seatBookingRepo := NewSeatBookingRepository(r.db, r.logger)
		if err := seatBookingRepo.UpdateStatusBatchWithTransaction(ctx, tx, seatBookings, status); err != nil {
			return fmt.Errorf("failed to update seat bookings in transaction: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"booking_id": id,
		"status":     status,
	}).Info("Booking status updated with transaction successfully")
	return nil
}
