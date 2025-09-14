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
type waitlistRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewWaitlistRepository(db *infrastructure.Database, logger *logrus.Logger) domain.WaitlistRepository {
	return &waitlistRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createWaitlistEntryQuery = `
		INSERT INTO waitlist (id, event_id, user_id, requested_qty, created_at)
		VALUES ($1, $2, $3, $4, $5)`
	getWaitlistByEventIDQuery = `
		SELECT id, event_id, user_id, requested_qty, created_at
		FROM waitlist
		WHERE event_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3`
	getWaitlistByUserAndEventQuery = `
		SELECT id, event_id, user_id, requested_qty, created_at
		FROM waitlist
		WHERE user_id = $1 AND event_id = $2`
	getOldestWaitlistEntriesQuery = `
		SELECT id, event_id, user_id, requested_qty, created_at
		FROM waitlist
		WHERE event_id = $1
		ORDER BY created_at ASC
		LIMIT $2`
	deleteWaitlistEntryQuery = `
		DELETE FROM waitlist
		WHERE id = $1`
	deleteWaitlistByEventAndUserQuery = `
		DELETE FROM waitlist
		WHERE event_id = $1 AND user_id = $2`
	countWaitlistByEventQuery = `
		SELECT COUNT(*)
		FROM waitlist
		WHERE event_id = $1`
)
func (r *waitlistRepository) Create(ctx context.Context, entry *domain.WaitlistEntry) error {
	entry.ID = uuid.New()
	entry.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createWaitlistEntryQuery,
		entry.ID, entry.EventID, entry.UserID, entry.RequestedQty, entry.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create waitlist entry: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"waitlist_id": entry.ID,
		"event_id":    entry.EventID,
		"user_id":     entry.UserID,
		"requested_qty": entry.RequestedQty,
	}).Info("Waitlist entry created successfully")
	return nil
}
func (r *waitlistRepository) GetByEventID(ctx context.Context, eventID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.WaitlistEntry], error) {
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
	err := r.db.GetPool().QueryRow(ctx, countWaitlistByEventQuery, eventID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count waitlist entries by event: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, getWaitlistByEventIDQuery, eventID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list waitlist entries by event: %w", err)
	}
	defer rows.Close()
	var entries []domain.WaitlistEntry
	for rows.Next() {
		var entry domain.WaitlistEntry
		err := rows.Scan(
			&entry.ID, &entry.EventID, &entry.UserID, &entry.RequestedQty, &entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan waitlist entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate waitlist entries: %w", err)
	}
	return &domain.PaginatedResponse[domain.WaitlistEntry]{
		Data:       entries,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
func (r *waitlistRepository) GetByUserAndEvent(ctx context.Context, userID, eventID uuid.UUID) (*domain.WaitlistEntry, error) {
	var entry domain.WaitlistEntry
	err := r.db.GetPool().QueryRow(ctx, getWaitlistByUserAndEventQuery, userID, eventID).Scan(
		&entry.ID, &entry.EventID, &entry.UserID, &entry.RequestedQty, &entry.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get waitlist entry by user and event: %w", err)
	}
	return &entry, nil
}
func (r *waitlistRepository) GetOldestEntries(ctx context.Context, eventID uuid.UUID, limit int) ([]domain.WaitlistEntry, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.GetPool().Query(ctx, getOldestWaitlistEntriesQuery, eventID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get oldest waitlist entries: %w", err)
	}
	defer rows.Close()
	var entries []domain.WaitlistEntry
	for rows.Next() {
		var entry domain.WaitlistEntry
		err := rows.Scan(
			&entry.ID, &entry.EventID, &entry.UserID, &entry.RequestedQty, &entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan waitlist entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate waitlist entries: %w", err)
	}
	return entries, nil
}
func (r *waitlistRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteWaitlistEntryQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete waitlist entry: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithField("waitlist_id", id).Info("Waitlist entry deleted successfully")
	return nil
}
func (r *waitlistRepository) DeleteByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteWaitlistByEventAndUserQuery, eventID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete waitlist entry by event and user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithFields(logrus.Fields{
		"event_id": eventID,
		"user_id":  userID,
	}).Info("Waitlist entry deleted by event and user successfully")
	return nil
}
