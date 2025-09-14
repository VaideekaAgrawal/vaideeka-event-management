package repositories
import (
	"context"
	"fmt"
	"strings"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)
type seatRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewSeatRepository(db *infrastructure.Database, logger *logrus.Logger) domain.SeatRepository {
	return &seatRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createSeatQuery = `
		INSERT INTO seats (id, event_id, seat_label, section, row_label, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	getSeatByIDQuery = `
		SELECT id, event_id, seat_label, section, row_label, status, created_at
		FROM seats
		WHERE id = $1`
	getSeatsByEventIDQuery = `
		SELECT id, event_id, seat_label, section, row_label, status, created_at
		FROM seats
		WHERE event_id = $1
		ORDER BY section, row_label, seat_label`
	getAvailableSeatsQuery = `
		SELECT id, event_id, seat_label, section, row_label, status, created_at
		FROM seats
		WHERE event_id = $1 AND status = 'available'
		ORDER BY section, row_label, seat_label`
	updateSeatStatusQuery = `
		UPDATE seats
		SET status = $2
		WHERE id = $1`
	deleteSeatsByEventIDQuery = `
		DELETE FROM seats
		WHERE event_id = $1`
	lockSeatsQuery = `
		SELECT id, event_id, seat_label, section, row_label, status, created_at
		FROM seats
		WHERE id = ANY($1) AND status = 'available'
		FOR UPDATE`
	updateSeatStatusBatchQuery = `
		UPDATE seats
		SET status = $2
		WHERE id = ANY($1)`
)
func (r *seatRepository) Create(ctx context.Context, seat *domain.Seat) error {
	seat.ID = uuid.New()
	seat.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createSeatQuery,
		seat.ID, seat.EventID, seat.SeatLabel, seat.Section, seat.RowLabel, seat.Status, seat.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create seat: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"seat_id":    seat.ID,
		"event_id":   seat.EventID,
		"seat_label": seat.SeatLabel,
		"status":     seat.Status,
	}).Info("Seat created successfully")
	return nil
}
func (r *seatRepository) CreateBatch(ctx context.Context, seats []domain.Seat) error {
	if len(seats) == 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	for i := range seats {
		seats[i].ID = uuid.New()
		seats[i].CreatedAt = time.Now()
		_, err := tx.Exec(ctx, createSeatQuery,
			seats[i].ID, seats[i].EventID, seats[i].SeatLabel, seats[i].Section, seats[i].RowLabel, seats[i].Status, seats[i].CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to create seat %d in batch: %w", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	r.logger.WithField("count", len(seats)).Info("Seats created in batch successfully")
	return nil
}
func (r *seatRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Seat, error) {
	var seat domain.Seat
	err := r.db.GetPool().QueryRow(ctx, getSeatByIDQuery, id).Scan(
		&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get seat by ID: %w", err)
	}
	return &seat, nil
}
func (r *seatRepository) GetByEventID(ctx context.Context, eventID uuid.UUID) ([]domain.Seat, error) {
	rows, err := r.db.GetPool().Query(ctx, getSeatsByEventIDQuery, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get seats by event ID: %w", err)
	}
	defer rows.Close()
	var seats []domain.Seat
	for rows.Next() {
		var seat domain.Seat
		err := rows.Scan(
			&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate seats: %w", err)
	}
	return seats, nil
}
func (r *seatRepository) GetAvailableSeats(ctx context.Context, eventID uuid.UUID) ([]domain.Seat, error) {
	rows, err := r.db.GetPool().Query(ctx, getAvailableSeatsQuery, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get available seats: %w", err)
	}
	defer rows.Close()
	var seats []domain.Seat
	for rows.Next() {
		var seat domain.Seat
		err := rows.Scan(
			&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate seats: %w", err)
	}
	return seats, nil
}
func (r *seatRepository) GetSeatsByIDs(ctx context.Context, seatIDs []uuid.UUID) ([]domain.Seat, error) {
	if len(seatIDs) == 0 {
		return []domain.Seat{}, nil
	}
	seatIDStrings := make([]string, len(seatIDs))
	for i, id := range seatIDs {
		seatIDStrings[i] = id.String()
	}
	query := fmt.Sprintf(`
		SELECT id, event_id, seat_label, section, row_label, status, created_at
		FROM seats
		WHERE id IN ('%s')
		ORDER BY section, row_label, seat_label`,
		strings.Join(seatIDStrings, "','"))
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get seats by IDs: %w", err)
	}
	defer rows.Close()
	var seats []domain.Seat
	for rows.Next() {
		var seat domain.Seat
		err := rows.Scan(
			&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate seats: %w", err)
	}
	return seats, nil
}
func (r *seatRepository) UpdateStatus(ctx context.Context, seatID uuid.UUID, status domain.SeatStatus) error {
	result, err := r.db.GetPool().Exec(ctx, updateSeatStatusQuery, seatID, status)
	if err != nil {
		return fmt.Errorf("failed to update seat status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithFields(logrus.Fields{
		"seat_id": seatID,
		"status":  status,
	}).Info("Seat status updated successfully")
	return nil
}
func (r *seatRepository) UpdateStatusBatch(ctx context.Context, seatIDs []uuid.UUID, status domain.SeatStatus) error {
	if len(seatIDs) == 0 {
		return nil
	}
	result, err := r.db.GetPool().Exec(ctx, updateSeatStatusBatchQuery, seatIDs, status)
	if err != nil {
		return fmt.Errorf("failed to update seat status batch: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"seat_count": len(seatIDs),
		"status":     status,
		"updated":    result.RowsAffected(),
	}).Info("Seat status updated in batch successfully")
	return nil
}
func (r *seatRepository) LockSeats(ctx context.Context, seatIDs []uuid.UUID) ([]domain.Seat, error) {
	if len(seatIDs) == 0 {
		return []domain.Seat{}, nil
	}
	rows, err := r.db.GetPool().Query(ctx, lockSeatsQuery, seatIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to lock seats: %w", err)
	}
	defer rows.Close()
	var seats []domain.Seat
	for rows.Next() {
		var seat domain.Seat
		err := rows.Scan(
			&seat.ID, &seat.EventID, &seat.SeatLabel, &seat.Section, &seat.RowLabel, &seat.Status, &seat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan locked seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate locked seats: %w", err)
	}
	if len(seats) != len(seatIDs) {
		return nil, domain.ErrSeatNotAvailable
	}
	r.logger.WithFields(logrus.Fields{
		"requested_seats": len(seatIDs),
		"locked_seats":    len(seats),
	}).Info("Seats locked successfully")
	return seats, nil
}
func (r *seatRepository) DeleteByEventID(ctx context.Context, eventID uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteSeatsByEventIDQuery, eventID)
	if err != nil {
		return fmt.Errorf("failed to delete seats by event ID: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id":      eventID,
		"deleted_count": result.RowsAffected(),
	}).Info("Seats deleted by event ID successfully")
	return nil
}
