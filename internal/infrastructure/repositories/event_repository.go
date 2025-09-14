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
type eventRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewEventRepository(db *infrastructure.Database, logger *logrus.Logger) domain.EventRepository {
	return &eventRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createEventQuery = `
		INSERT INTO events (id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	getEventByIDQuery = `
		SELECT id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at
		FROM events
		WHERE id = $1`
	updateEventQuery = `
		UPDATE events
		SET name = $2, venue = $3, address = $4, start_time = $5, end_time = $6, capacity = $7, is_seated = $8, metadata = $9
		WHERE id = $1`
	deleteEventQuery = `
		DELETE FROM events
		WHERE id = $1`
	listEventsQuery = `
		SELECT id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at
		FROM events
		WHERE ($1::timestamptz IS NULL OR start_time >= $1)
		AND ($2::timestamptz IS NULL OR start_time <= $2)
		AND ($3::bool IS NULL OR is_seated = $3)
		ORDER BY start_time ASC
		LIMIT $4 OFFSET $5`
	countEventsQuery = `
		SELECT COUNT(*)
		FROM events
		WHERE ($1::timestamptz IS NULL OR start_time >= $1)
		AND ($2::timestamptz IS NULL OR start_time <= $2)
		AND ($3::bool IS NULL OR is_seated = $3)`
	getEventsByOrganizerQuery = `
		SELECT id, organizer_id, name, venue, address, start_time, end_time, capacity, tickets_sold, is_seated, metadata, created_at
		FROM events
		WHERE organizer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`
	countEventsByOrganizerQuery = `
		SELECT COUNT(*)
		FROM events
		WHERE organizer_id = $1`
	incrementTicketsSoldQuery = `
		UPDATE events 
		SET tickets_sold = tickets_sold + $2 
		WHERE id = $1 AND (tickets_sold + $2) <= capacity
		RETURNING tickets_sold, capacity`
	decrementTicketsSoldQuery = `
		UPDATE events 
		SET tickets_sold = tickets_sold - $2 
		WHERE id = $1 AND tickets_sold >= $2`
)
func (r *eventRepository) Create(ctx context.Context, event *domain.Event) error {
	event.ID = uuid.New()
	event.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createEventQuery,
		event.ID, event.OrganizerID, event.Name, event.Venue, event.Address,
		event.StartTime, event.EndTime, event.Capacity, event.TicketsSold,
		event.IsSeated, event.Metadata, event.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id": event.ID,
		"name":     event.Name,
		"capacity": event.Capacity,
	}).Info("Event created successfully")
	return nil
}
func (r *eventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	var event domain.Event
	var organizerID infrastructure.NullableUUID
	var metadataBytes []byte
	err := r.db.GetPool().QueryRow(ctx, getEventByIDQuery, id).Scan(
		&event.ID, &organizerID, &event.Name, &event.Venue, &event.Address,
		&event.StartTime, &event.EndTime, &event.Capacity, &event.TicketsSold,
		&event.IsSeated, &metadataBytes, &event.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get event by ID: %w", err)
	}
	if organizerID.Valid {
		if parsedUUID, err := uuid.Parse(organizerID.UUID); err == nil {
			event.OrganizerID = &parsedUUID
		}
	}
	if len(metadataBytes) > 0 {
		if err := json.Unmarshal(metadataBytes, &event.Metadata); err != nil {
			r.logger.WithError(err).Warn("Failed to unmarshal event metadata")
			event.Metadata = make(map[string]any)
		}
	}
	event.SeatsLeft = event.Capacity - event.TicketsSold
	return &event, nil
}
func (r *eventRepository) Update(ctx context.Context, event *domain.Event) error {
	_, err := r.db.GetPool().Exec(ctx, updateEventQuery,
		event.ID, event.Name, event.Venue, event.Address, event.StartTime,
		event.EndTime, event.Capacity, event.IsSeated, event.Metadata)
	if err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id": event.ID,
		"name":     event.Name,
	}).Info("Event updated successfully")
	return nil
}
func (r *eventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteEventQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithField("event_id", id).Info("Event deleted successfully")
	return nil
}
func (r *eventRepository) List(ctx context.Context, req domain.EventListRequest) (*domain.PaginatedResponse[domain.Event], error) {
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
	err := r.db.GetPool().QueryRow(ctx, countEventsQuery, req.From, req.To, req.IsSeated).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count events: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, listEventsQuery, req.From, req.To, req.IsSeated, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()
	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		var organizerID infrastructure.NullableUUID
		var metadataBytes []byte
		err := rows.Scan(
			&event.ID, &organizerID, &event.Name, &event.Venue, &event.Address,
			&event.StartTime, &event.EndTime, &event.Capacity, &event.TicketsSold,
			&event.IsSeated, &metadataBytes, &event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		if organizerID.Valid {
			if parsedUUID, err := uuid.Parse(organizerID.UUID); err == nil {
			event.OrganizerID = &parsedUUID
		}
		}
		if len(metadataBytes) > 0 {
			if err := json.Unmarshal(metadataBytes, &event.Metadata); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal event metadata")
				event.Metadata = make(map[string]any)
			}
		}
		event.SeatsLeft = event.Capacity - event.TicketsSold
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate events: %w", err)
	}
	return &domain.PaginatedResponse[domain.Event]{
		Data:       events,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
func (r *eventRepository) GetByOrganizer(ctx context.Context, organizerID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Event], error) {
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
	err := r.db.GetPool().QueryRow(ctx, countEventsByOrganizerQuery, organizerID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count events by organizer: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, getEventsByOrganizerQuery, organizerID, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events by organizer: %w", err)
	}
	defer rows.Close()
	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		var metadataBytes []byte
		err := rows.Scan(
			&event.ID, &event.OrganizerID, &event.Name, &event.Venue, &event.Address,
			&event.StartTime, &event.EndTime, &event.Capacity, &event.TicketsSold,
			&event.IsSeated, &metadataBytes, &event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		if len(metadataBytes) > 0 {
			if err := json.Unmarshal(metadataBytes, &event.Metadata); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal event metadata")
				event.Metadata = make(map[string]any)
			}
		}
		event.SeatsLeft = event.Capacity - event.TicketsSold
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate events: %w", err)
	}
	return &domain.PaginatedResponse[domain.Event]{
		Data:       events,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
func (r *eventRepository) IncrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) (int, int, error) {
	var ticketsSold, capacity int
	err := r.db.GetPool().QueryRow(ctx, incrementTicketsSoldQuery, eventID, quantity).Scan(&ticketsSold, &capacity)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, 0, domain.ErrEventSoldOut
		}
		return 0, 0, fmt.Errorf("failed to increment tickets sold: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"event_id":      eventID,
		"quantity":      quantity,
		"tickets_sold":  ticketsSold,
		"capacity":      capacity,
	}).Info("Tickets sold incremented successfully")
	return ticketsSold, capacity, nil
}
func (r *eventRepository) DecrementTicketsSold(ctx context.Context, eventID uuid.UUID, quantity int) error {
	result, err := r.db.GetPool().Exec(ctx, decrementTicketsSoldQuery, eventID, quantity)
	if err != nil {
		return fmt.Errorf("failed to decrement tickets sold: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithFields(logrus.Fields{
		"event_id": eventID,
		"quantity": quantity,
	}).Info("Tickets sold decremented successfully")
	return nil
}
