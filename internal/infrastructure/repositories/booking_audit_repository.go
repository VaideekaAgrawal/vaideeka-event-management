package repositories
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type bookingAuditRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewBookingAuditRepository(db *infrastructure.Database, logger *logrus.Logger) domain.BookingAuditRepository {
	return &bookingAuditRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createBookingAuditQuery = `
		INSERT INTO booking_audit (id, booking_id, event_id, user_id, action, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	getBookingAuditsByBookingIDQuery = `
		SELECT id, booking_id, event_id, user_id, action, payload, created_at
		FROM booking_audit
		WHERE booking_id = $1
		ORDER BY created_at DESC`
	getBookingAuditsByEventIDQuery = `
		SELECT id, booking_id, event_id, user_id, action, payload, created_at
		FROM booking_audit
		WHERE event_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	countBookingAuditsByEventQuery = `
		SELECT COUNT(*)
		FROM booking_audit
		WHERE event_id = $1`
)
func (r *bookingAuditRepository) Create(ctx context.Context, audit *domain.BookingAudit) error {
	audit.ID = uuid.New()
	audit.CreatedAt = time.Now()
	var payloadJSON []byte
	if audit.Payload != nil {
		var err error
		payloadJSON, err = json.Marshal(audit.Payload)
		if err != nil {
			return fmt.Errorf("failed to marshal audit payload: %w", err)
		}
	}
	_, err := r.db.GetPool().Exec(ctx, createBookingAuditQuery,
		audit.ID, audit.BookingID, audit.EventID, audit.UserID, audit.Action, payloadJSON, audit.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create booking audit: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"audit_id":    audit.ID,
		"booking_id":  audit.BookingID,
		"event_id":    audit.EventID,
		"user_id":     audit.UserID,
		"action":      audit.Action,
	}).Info("Booking audit created successfully")
	return nil
}
func (r *bookingAuditRepository) GetByBookingID(ctx context.Context, bookingID uuid.UUID) ([]domain.BookingAudit, error) {
	rows, err := r.db.GetPool().Query(ctx, getBookingAuditsByBookingIDQuery, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking audits by booking ID: %w", err)
	}
	defer rows.Close()
	var audits []domain.BookingAudit
	for rows.Next() {
		var audit domain.BookingAudit
		var bookingID, eventID, userID infrastructure.NullableUUID
		var payloadJSON []byte
		err := rows.Scan(
			&audit.ID, &bookingID, &eventID, &userID, &audit.Action, &payloadJSON, &audit.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking audit: %w", err)
		}
		if bookingID.Valid {
			if parsedUUID, err := uuid.Parse(bookingID.UUID); err == nil {
				audit.BookingID = &parsedUUID
			}
		}
		if eventID.Valid {
			if parsedUUID, err := uuid.Parse(eventID.UUID); err == nil {
				audit.EventID = &parsedUUID
			}
		}
		if userID.Valid {
			if parsedUUID, err := uuid.Parse(userID.UUID); err == nil {
				audit.UserID = &parsedUUID
			}
		}
		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &audit.Payload); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal audit payload")
				audit.Payload = make(map[string]any)
			}
		}
		audits = append(audits, audit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate booking audits: %w", err)
	}
	return audits, nil
}
func (r *bookingAuditRepository) GetByEventID(ctx context.Context, eventID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.BookingAudit], error) {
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
	err := r.db.GetPool().QueryRow(ctx, countBookingAuditsByEventQuery, eventID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count booking audits by event: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, getBookingAuditsByEventIDQuery, eventID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list booking audits by event: %w", err)
	}
	defer rows.Close()
	var audits []domain.BookingAudit
	for rows.Next() {
		var audit domain.BookingAudit
		var bookingID, eventID, userID infrastructure.NullableUUID
		var payloadJSON []byte
		err := rows.Scan(
			&audit.ID, &bookingID, &eventID, &userID, &audit.Action, &payloadJSON, &audit.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking audit: %w", err)
		}
		if bookingID.Valid {
			if parsedUUID, err := uuid.Parse(bookingID.UUID); err == nil {
				audit.BookingID = &parsedUUID
			}
		}
		if eventID.Valid {
			if parsedUUID, err := uuid.Parse(eventID.UUID); err == nil {
				audit.EventID = &parsedUUID
			}
		}
		if userID.Valid {
			if parsedUUID, err := uuid.Parse(userID.UUID); err == nil {
				audit.UserID = &parsedUUID
			}
		}
		if len(payloadJSON) > 0 {
			if err := json.Unmarshal(payloadJSON, &audit.Payload); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal audit payload")
				audit.Payload = make(map[string]any)
			}
		}
		audits = append(audits, audit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate booking audits: %w", err)
	}
	return &domain.PaginatedResponse[domain.BookingAudit]{
		Data:       audits,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
