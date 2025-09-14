package repositories
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)
type reservationRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewReservationRepository(db *infrastructure.Database, logger *logrus.Logger) domain.ReservationRepository {
	return &reservationRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createReservationQuery = `
		INSERT INTO reservations (id, user_id, event_id, qty, seat_ids, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	getReservationByIDQuery = `
		SELECT id, user_id, event_id, qty, seat_ids, expires_at, created_at
		FROM reservations
		WHERE id = $1`
	getExpiredReservationsQuery = `
		SELECT id, user_id, event_id, qty, seat_ids, expires_at, created_at
		FROM reservations
		WHERE expires_at < $1
		ORDER BY expires_at ASC`
	deleteReservationQuery = `
		DELETE FROM reservations
		WHERE id = $1`
	deleteExpiredReservationsQuery = `
		DELETE FROM reservations
		WHERE expires_at < $1`
)
func (r *reservationRepository) Create(ctx context.Context, reservation *domain.Reservation) error {
	reservation.ID = uuid.New()
	reservation.CreatedAt = time.Now()
	var seatIDsJSON []byte
	if len(reservation.SeatIDs) > 0 {
		var err error
		seatIDsJSON, err = json.Marshal(reservation.SeatIDs)
		if err != nil {
			return fmt.Errorf("failed to marshal seat IDs: %w", err)
		}
	}
	_, err := r.db.GetPool().Exec(ctx, createReservationQuery,
		reservation.ID, reservation.UserID, reservation.EventID, reservation.Quantity,
		seatIDsJSON, reservation.ExpiresAt, reservation.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create reservation: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"reservation_id": reservation.ID,
		"user_id":        reservation.UserID,
		"event_id":       reservation.EventID,
		"quantity":       reservation.Quantity,
		"expires_at":     reservation.ExpiresAt,
	}).Info("Reservation created successfully")
	return nil
}
func (r *reservationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error) {
	var reservation domain.Reservation
	var seatIDsJSON []byte
	err := r.db.GetPool().QueryRow(ctx, getReservationByIDQuery, id).Scan(
		&reservation.ID, &reservation.UserID, &reservation.EventID, &reservation.Quantity,
		&seatIDsJSON, &reservation.ExpiresAt, &reservation.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get reservation by ID: %w", err)
	}
	if len(seatIDsJSON) > 0 {
		if err := json.Unmarshal(seatIDsJSON, &reservation.SeatIDs); err != nil {
			r.logger.WithError(err).Warn("Failed to unmarshal seat IDs")
			reservation.SeatIDs = []uuid.UUID{}
		}
	}
	return &reservation, nil
}
func (r *reservationRepository) GetExpired(ctx context.Context, before time.Time) ([]domain.Reservation, error) {
	rows, err := r.db.GetPool().Query(ctx, getExpiredReservationsQuery, before)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired reservations: %w", err)
	}
	defer rows.Close()
	var reservations []domain.Reservation
	for rows.Next() {
		var reservation domain.Reservation
		var seatIDsJSON []byte
		err := rows.Scan(
			&reservation.ID, &reservation.UserID, &reservation.EventID, &reservation.Quantity,
			&seatIDsJSON, &reservation.ExpiresAt, &reservation.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reservation: %w", err)
		}
		if len(seatIDsJSON) > 0 {
			if err := json.Unmarshal(seatIDsJSON, &reservation.SeatIDs); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal seat IDs")
				reservation.SeatIDs = []uuid.UUID{}
			}
		}
		reservations = append(reservations, reservation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate reservations: %w", err)
	}
	return reservations, nil
}
func (r *reservationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteReservationQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete reservation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithField("reservation_id", id).Info("Reservation deleted successfully")
	return nil
}
func (r *reservationRepository) DeleteExpired(ctx context.Context, before time.Time) error {
	result, err := r.db.GetPool().Exec(ctx, deleteExpiredReservationsQuery, before)
	if err != nil {
		return fmt.Errorf("failed to delete expired reservations: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"before":        before,
		"deleted_count": result.RowsAffected(),
	}).Info("Expired reservations deleted successfully")
	return nil
}
