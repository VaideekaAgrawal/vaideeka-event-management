package services
import (
	"context"
	"fmt"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type EventService struct {
	userRepo  domain.UserRepository
	eventRepo domain.EventRepository
	seatRepo  domain.SeatRepository
	db        *infrastructure.Database
	logger    *logrus.Logger
}
func NewEventService(
	userRepo domain.UserRepository,
	eventRepo domain.EventRepository,
	seatRepo domain.SeatRepository,
	db *infrastructure.Database,
	logger *logrus.Logger,
) *EventService {
	return &EventService{
		userRepo:  userRepo,
		eventRepo: eventRepo,
		seatRepo:  seatRepo,
		db:        db,
		logger:    logger,
	}
}
func (s *EventService) CreateEvent(ctx context.Context, req domain.CreateEventRequest, organizerID *uuid.UUID) (*domain.Event, error) {
	if err := s.validateCreateEventRequest(req); err != nil {
		return nil, err
	}
	event := &domain.Event{
		OrganizerID: organizerID,
		Name:        req.Name,
		Venue:       req.Venue,
		Address:     req.Address,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Capacity:    req.Capacity,
		TicketsSold: 0,
		IsSeated:    req.IsSeated,
		Metadata:    req.Metadata,
	}
	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}
	if req.IsSeated {
		if err := s.createSeatsForEvent(ctx, event.ID, req.Capacity); err != nil {
			s.logger.WithError(err).WithField("event_id", event.ID).Error("Failed to create seats for event")
		}
	}
	s.logger.WithFields(logrus.Fields{
		"event_id":    event.ID,
		"name":        event.Name,
		"capacity":    event.Capacity,
		"is_seated":   event.IsSeated,
		"organizer_id": organizerID,
	}).Info("Event created successfully")
	return event, nil
}
func (s *EventService) validateCreateEventRequest(req domain.CreateEventRequest) error {
	if req.Name == "" {
		return fmt.Errorf("event name is required")
	}
	if req.Capacity <= 0 {
		return fmt.Errorf("event capacity must be greater than 0")
	}
	if req.StartTime != nil && req.EndTime != nil {
		if req.EndTime.Before(*req.StartTime) {
			return fmt.Errorf("end time must be after start time")
		}
	}
	return nil
}
func (s *EventService) createSeatsForEvent(ctx context.Context, eventID uuid.UUID, capacity int) error {
	seats := make([]domain.Seat, capacity)
	seatsPerRow := 10
	sections := []string{"A", "B", "C", "D", "E"}
	sectionIndex := 0
	rowNumber := 1
	seatNumber := 1
	for i := 0; i < capacity; i++ {
		section := sections[sectionIndex]
		rowLabel := fmt.Sprintf("%d", rowNumber)
		seatLabel := fmt.Sprintf("%s%d", section, seatNumber)
		seats[i] = domain.Seat{
			EventID:   eventID,
			SeatLabel: seatLabel,
			Section:   section,
			RowLabel:  rowLabel,
			Status:    domain.SeatStatusAvailable,
		}
		seatNumber++
		if seatNumber > seatsPerRow {
			seatNumber = 1
			rowNumber++
		}
		if rowNumber > 20 { 
			rowNumber = 1
			sectionIndex = (sectionIndex + 1) % len(sections)
		}
	}
	if err := s.seatRepo.CreateBatch(ctx, seats); err != nil {
		return fmt.Errorf("failed to create seats batch: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"event_id": eventID,
		"seats_count": len(seats),
	}).Info("Seats created for event successfully")
	return nil
}
func (s *EventService) UpdateEvent(ctx context.Context, eventID uuid.UUID, req domain.UpdateEventRequest, organizerID *uuid.UUID) (*domain.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	if organizerID != nil && event.OrganizerID != nil && *event.OrganizerID != *organizerID {
		return nil, domain.ErrForbidden
	}
	if err := s.validateUpdateEventRequest(req); err != nil {
		return nil, err
	}
	if req.Name != nil {
		event.Name = *req.Name
	}
	if req.Venue != nil {
		event.Venue = *req.Venue
	}
	if req.Address != nil {
		event.Address = *req.Address
	}
	if req.StartTime != nil {
		event.StartTime = req.StartTime
	}
	if req.EndTime != nil {
		event.EndTime = req.EndTime
	}
	if req.Capacity != nil {
		if *req.Capacity < event.TicketsSold {
			return nil, fmt.Errorf("cannot reduce capacity below tickets already sold (%d)", event.TicketsSold)
		}
		event.Capacity = *req.Capacity
	}
	if req.IsSeated != nil {
		event.IsSeated = *req.IsSeated
	}
	if req.Metadata != nil {
		event.Metadata = req.Metadata
	}
	if err := s.eventRepo.Update(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to update event: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"event_id": eventID,
		"name":     event.Name,
	}).Info("Event updated successfully")
	return event, nil
}
func (s *EventService) validateUpdateEventRequest(req domain.UpdateEventRequest) error {
	if req.StartTime != nil && req.EndTime != nil {
		if req.EndTime.Before(*req.StartTime) {
			return fmt.Errorf("end time must be after start time")
		}
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return fmt.Errorf("event capacity must be greater than 0")
	}
	return nil
}
func (s *EventService) GetEvent(ctx context.Context, eventID uuid.UUID) (*domain.Event, error) {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if event.IsSeated {
		seats, err := s.seatRepo.GetByEventID(ctx, eventID)
		if err != nil {
			s.logger.WithError(err).WithField("event_id", eventID).Warn("Failed to load seats for event")
		} else {
			event.Seats = seats
		}
	}
	return event, nil
}
func (s *EventService) ListEvents(ctx context.Context, req domain.EventListRequest) (*domain.PaginatedResponse[domain.Event], error) {
	return s.eventRepo.List(ctx, req)
}
func (s *EventService) GetEventsByOrganizer(ctx context.Context, organizerID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Event], error) {
	return s.eventRepo.GetByOrganizer(ctx, organizerID, req)
}
func (s *EventService) DeleteEvent(ctx context.Context, eventID uuid.UUID, organizerID *uuid.UUID) error {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("failed to get event: %w", err)
	}
	if organizerID != nil && event.OrganizerID != nil && *event.OrganizerID != *organizerID {
		return domain.ErrForbidden
	}
	if err := s.eventRepo.Delete(ctx, eventID); err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"event_id": eventID,
		"organizer_id": organizerID,
	}).Info("Event deleted successfully")
	return nil
}
func (s *EventService) GetAvailableSeats(ctx context.Context, eventID uuid.UUID) ([]domain.Seat, error) {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	if !event.IsSeated {
		return nil, fmt.Errorf("event is not a seated event")
	}
	return s.seatRepo.GetAvailableSeats(ctx, eventID)
}
func (s *EventService) GetEventCapacity(ctx context.Context, eventID uuid.UUID) (capacity, sold, available int, err error) {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to get event: %w", err)
	}
	capacity = event.Capacity
	sold = event.TicketsSold
	available = capacity - sold
	return capacity, sold, available, nil
}
