package services
import (
	"context"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type BookingService struct {
	userRepo        domain.UserRepository
	eventRepo       domain.EventRepository
	seatRepo        domain.SeatRepository
	bookingRepo     domain.BookingRepository
	seatBookingRepo domain.SeatBookingRepository
	waitlistRepo    domain.WaitlistRepository
	auditRepo       domain.BookingAuditRepository
	db              *infrastructure.Database
	logger          *logrus.Logger
}
func NewBookingService(
	userRepo domain.UserRepository,
	eventRepo domain.EventRepository,
	seatRepo domain.SeatRepository,
	bookingRepo domain.BookingRepository,
	seatBookingRepo domain.SeatBookingRepository,
	waitlistRepo domain.WaitlistRepository,
	auditRepo domain.BookingAuditRepository,
	db *infrastructure.Database,
	logger *logrus.Logger,
) *BookingService {
	return &BookingService{
		userRepo:        userRepo,
		eventRepo:       eventRepo,
		seatRepo:        seatRepo,
		bookingRepo:     bookingRepo,
		seatBookingRepo: seatBookingRepo,
		waitlistRepo:    waitlistRepo,
		auditRepo:       auditRepo,
		db:              db,
		logger:          logger,
	}
}
func (s *BookingService) CreateBooking(ctx context.Context, req domain.BookingRequest, userID, eventID uuid.UUID) (*domain.Booking, error) {
	if req.IdempotencyKey != "" {
		existingBooking, err := s.bookingRepo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
		if err == nil {
			s.logger.WithFields(logrus.Fields{
				"idempotency_key": req.IdempotencyKey,
				"booking_id":      existingBooking.ID,
			}).Info("Duplicate booking request detected, returning existing booking")
			return existingBooking, nil
		}
		if err != domain.ErrNotFound {
			return nil, fmt.Errorf("failed to check for duplicate booking: %w", err)
		}
	}
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	if err := s.validateBookingRequest(req, event); err != nil {
		return nil, err
	}
	var booking *domain.Booking
	err = infrastructure.ExecuteWithRetry(ctx, func() error {
		var retryErr error
		booking, retryErr = s.executeBooking(ctx, req, userID, eventID, event)
		return retryErr
	}, 5)
	if err != nil {
		return nil, err
	}
	if err := s.createBookingAudit(ctx, booking, domain.AuditActionCreated, map[string]any{
		"quantity":         req.Quantity,
		"idempotency_key":  req.IdempotencyKey,
		"seat_ids":         req.SeatIDs,
	}); err != nil {
		s.logger.WithError(err).Warn("Failed to create booking audit record")
	}
	s.logger.WithFields(logrus.Fields{
		"booking_id": booking.ID,
		"user_id":    userID,
		"event_id":   eventID,
		"quantity":   req.Quantity,
	}).Info("Booking created successfully")
	return booking, nil
}
func (s *BookingService) executeBooking(ctx context.Context, req domain.BookingRequest, userID, eventID uuid.UUID, event *domain.Event) (*domain.Booking, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	var seatBookings []domain.SeatBooking
	if event.IsSeated && len(req.SeatIDs) > 0 {
		seats, err := s.seatRepo.LockSeats(ctx, req.SeatIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to lock seats: %w", err)
		}
		if len(seats) != len(req.SeatIDs) {
			return nil, domain.ErrSeatNotAvailable
		}
		for _, seat := range seats {
			if seat.EventID != eventID {
				return nil, domain.ErrInvalidSeatSelection
			}
		}
		for _, seat := range seats {
			seatBookings = append(seatBookings, domain.SeatBooking{
				SeatID: seat.ID,
			})
		}
	}
	ticketsSold, capacity, err := s.eventRepo.IncrementTicketsSold(ctx, eventID, req.Quantity)
	if err != nil {
		return nil, err
	}
	if ticketsSold > capacity {
		return nil, domain.ErrEventCapacityExceeded
	}
	booking := &domain.Booking{
		UserID:         userID,
		EventID:        eventID,
		Quantity:       req.Quantity,
		Status:         domain.BookingStatusActive,
		PriceCents:     event.Metadata["price_cents"].(int), 
		Currency:       "INR",
		IdempotencyKey: &req.IdempotencyKey,
		Comment:        req.Comment,
	}
	if err := s.bookingRepo.CreateWithTransaction(ctx, booking, seatBookings); err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}
	if len(seatBookings) > 0 {
		seatIDs := make([]uuid.UUID, len(seatBookings))
		for i, sb := range seatBookings {
			seatIDs[i] = sb.SeatID
		}
		if err := s.seatRepo.UpdateStatusBatch(ctx, seatIDs, domain.SeatStatusSold); err != nil {
			return nil, fmt.Errorf("failed to update seat statuses: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return booking, nil
}
func (s *BookingService) validateBookingRequest(req domain.BookingRequest, event *domain.Event) error {
	if req.Quantity <= 0 {
		return domain.ErrInvalidBookingQuantity
	}
	if event.IsSeated && len(req.SeatIDs) != req.Quantity {
		return domain.ErrInvalidSeatSelection
	}
	if !event.IsSeated && len(req.SeatIDs) > 0 {
		return domain.ErrInvalidSeatSelection
	}
	if event.StartTime != nil && event.StartTime.Before(time.Now()) {
		return domain.ErrEventSoldOut 
	}
	return nil
}
func (s *BookingService) CancelBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID, req domain.CancelBookingRequest) error {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}
	if booking.UserID != userID {
		return domain.ErrForbidden
	}
	if booking.Status == domain.BookingStatusCancelled {
		return domain.ErrBookingAlreadyCancelled
	}
	err = infrastructure.ExecuteWithRetry(ctx, func() error {
		return s.executeCancellation(ctx, booking)
	}, 5)
	if err != nil {
		return err
	}
	if err := s.createBookingAudit(ctx, booking, domain.AuditActionCancelled, map[string]any{
		"cancellation_comment": req.Comment,
	}); err != nil {
		s.logger.WithError(err).Warn("Failed to create cancellation audit record")
	}
	go func() {
		waitlistCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.processWaitlist(waitlistCtx, booking.EventID); err != nil {
			s.logger.WithError(err).WithField("event_id", booking.EventID).Error("Failed to process waitlist")
		}
	}()
	s.logger.WithFields(logrus.Fields{
		"booking_id": bookingID,
		"user_id":    userID,
		"quantity":   booking.Quantity,
	}).Info("Booking cancelled successfully")
	return nil
}
func (s *BookingService) executeCancellation(ctx context.Context, booking *domain.Booking) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	if err := s.bookingRepo.UpdateStatus(ctx, booking.ID, domain.BookingStatusCancelled); err != nil {
		return fmt.Errorf("failed to update booking status: %w", err)
	}
	if err := s.eventRepo.DecrementTicketsSold(ctx, booking.EventID, booking.Quantity); err != nil {
		return fmt.Errorf("failed to decrement tickets sold: %w", err)
	}
	seatBookings, err := s.seatBookingRepo.GetByBookingID(ctx, booking.ID)
	if err != nil && err != domain.ErrNotFound {
		return fmt.Errorf("failed to get seat bookings: %w", err)
	}
	if len(seatBookings) > 0 {
		seatIDs := make([]uuid.UUID, len(seatBookings))
		for i, sb := range seatBookings {
			seatIDs[i] = sb.SeatID
		}
		if err := s.seatRepo.UpdateStatusBatch(ctx, seatIDs, domain.SeatStatusAvailable); err != nil {
			return fmt.Errorf("failed to free seats: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
func (s *BookingService) processWaitlist(ctx context.Context, eventID uuid.UUID) error {
	event, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("failed to get event: %w", err)
	}
	availableTickets := event.Capacity - event.TicketsSold
	if availableTickets <= 0 {
		return nil 
	}
	waitlistEntries, err := s.waitlistRepo.GetOldestEntries(ctx, eventID, availableTickets)
	if err != nil {
		return fmt.Errorf("failed to get waitlist entries: %w", err)
	}
	for _, entry := range waitlistEntries {
		if availableTickets <= 0 {
			break
		}
		allocateQty := entry.RequestedQty
		if allocateQty > availableTickets {
			allocateQty = availableTickets
		}
		bookingReq := domain.BookingRequest{
			Quantity: allocateQty,
		}
		_, err := s.CreateBooking(ctx, bookingReq, entry.UserID, eventID)
		if err != nil {
			s.logger.WithError(err).WithFields(logrus.Fields{
				"waitlist_entry_id": entry.ID,
				"user_id":           entry.UserID,
				"event_id":          eventID,
			}).Error("Failed to create booking from waitlist")
			continue
		}
		if err := s.waitlistRepo.Delete(ctx, entry.ID); err != nil {
			s.logger.WithError(err).WithField("waitlist_entry_id", entry.ID).Error("Failed to remove waitlist entry")
		}
		availableTickets -= allocateQty
		s.logger.WithFields(logrus.Fields{
			"waitlist_entry_id": entry.ID,
			"user_id":           entry.UserID,
			"allocated_qty":     allocateQty,
		}).Info("Waitlist entry processed successfully")
	}
	return nil
}
func (s *BookingService) createBookingAudit(ctx context.Context, booking *domain.Booking, action domain.AuditAction, payload map[string]any) error {
	audit := &domain.BookingAudit{
		BookingID: &booking.ID,
		EventID:   &booking.EventID,
		UserID:    &booking.UserID,
		Action:    action,
		Payload:   payload,
	}
	return s.auditRepo.Create(ctx, audit)
}
func (s *BookingService) GetUserBookings(ctx context.Context, userID uuid.UUID, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.Booking], error) {
	return s.bookingRepo.GetByUserID(ctx, userID, req)
}
func (s *BookingService) GetBooking(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking.UserID != userID {
		return nil, domain.ErrForbidden
	}
	return booking, nil
}
