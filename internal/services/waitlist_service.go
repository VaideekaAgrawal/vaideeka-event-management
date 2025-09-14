package services
import (
	"context"
	"fmt"
	"evently/internal/domain"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type WaitlistService struct {
	userRepo     domain.UserRepository
	eventRepo    domain.EventRepository
	waitlistRepo domain.WaitlistRepository
	logger       *logrus.Logger
}
func NewWaitlistService(
	userRepo domain.UserRepository,
	eventRepo domain.EventRepository,
	waitlistRepo domain.WaitlistRepository,
	logger *logrus.Logger,
) *WaitlistService {
	return &WaitlistService{
		userRepo:     userRepo,
		eventRepo:    eventRepo,
		waitlistRepo: waitlistRepo,
		logger:       logger,
	}
}
func (s *WaitlistService) JoinWaitlist(ctx context.Context, req domain.WaitlistRequest, userID, eventID uuid.UUID) (*domain.WaitlistEntry, error) {
	if req.RequestedQty <= 0 {
		return nil, fmt.Errorf("requested quantity must be greater than 0")
	}
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	availableTickets := event.Capacity - event.TicketsSold
	if availableTickets > 0 {
		return nil, fmt.Errorf("event is not sold out, tickets are still available")
	}
	_, err = s.waitlistRepo.GetByUserAndEvent(ctx, userID, eventID)
	if err == nil {
		return nil, fmt.Errorf("user is already on the waitlist for this event")
	}
	if err != domain.ErrNotFound {
		return nil, fmt.Errorf("failed to check for existing waitlist entry: %w", err)
	}
	entry := &domain.WaitlistEntry{
		EventID:      eventID,
		UserID:       userID,
		RequestedQty: req.RequestedQty,
	}
	if err := s.waitlistRepo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("failed to create waitlist entry: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"waitlist_id":   entry.ID,
		"user_id":       userID,
		"event_id":      eventID,
		"requested_qty": req.RequestedQty,
	}).Info("User joined waitlist successfully")
	return entry, nil
}
func (s *WaitlistService) LeaveWaitlist(ctx context.Context, userID, eventID uuid.UUID) error {
	entry, err := s.waitlistRepo.GetByUserAndEvent(ctx, userID, eventID)
	if err != nil {
		if err == domain.ErrNotFound {
			return fmt.Errorf("user is not on the waitlist for this event")
		}
		return fmt.Errorf("failed to get waitlist entry: %w", err)
	}
	if err := s.waitlistRepo.Delete(ctx, entry.ID); err != nil {
		return fmt.Errorf("failed to remove user from waitlist: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"waitlist_id": entry.ID,
		"user_id":     userID,
		"event_id":    eventID,
	}).Info("User left waitlist successfully")
	return nil
}
func (s *WaitlistService) GetWaitlistStatus(ctx context.Context, userID, eventID uuid.UUID) (*domain.WaitlistEntry, error) {
	entry, err := s.waitlistRepo.GetByUserAndEvent(ctx, userID, eventID)
	if err != nil {
		if err == domain.ErrNotFound {
			return nil, nil 
		}
		return nil, fmt.Errorf("failed to get waitlist entry: %w", err)
	}
	return entry, nil
}
func (s *WaitlistService) GetEventWaitlist(ctx context.Context, eventID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.WaitlistEntry], error) {
	return s.waitlistRepo.GetByEventID(ctx, eventID, req)
}
func (s *WaitlistService) GetWaitlistPosition(ctx context.Context, userID, eventID uuid.UUID) (int, error) {
	entry, err := s.waitlistRepo.GetByUserAndEvent(ctx, userID, eventID)
	if err != nil {
		if err == domain.ErrNotFound {
			return 0, fmt.Errorf("user is not on the waitlist for this event")
		}
		return 0, fmt.Errorf("failed to get waitlist entry: %w", err)
	}
	waitlistResp, err := s.waitlistRepo.GetByEventID(ctx, eventID, domain.PaginationRequest{
		Page:     1,
		PageSize: 1000, 
	})
	if err != nil {
		return 0, fmt.Errorf("failed to get waitlist entries: %w", err)
	}
	for i, waitlistEntry := range waitlistResp.Data {
		if waitlistEntry.ID == entry.ID {
			return i + 1, nil
		}
	}
	return 0, fmt.Errorf("waitlist entry not found in event waitlist")
}
