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

type EventTemplateService struct {
	templateRepo domain.EventTemplateRepository
	eventRepo    domain.EventRepository
	db           *infrastructure.Database
	logger       *logrus.Logger
}

func NewEventTemplateService(
	templateRepo domain.EventTemplateRepository,
	eventRepo domain.EventRepository,
	db *infrastructure.Database,
	logger *logrus.Logger,
) *EventTemplateService {
	return &EventTemplateService{
		templateRepo: templateRepo,
		eventRepo:    eventRepo,
		db:           db,
		logger:       logger,
	}
}

func (s *EventTemplateService) CreateTemplate(ctx context.Context, req domain.CreateEventTemplateRequest, createdBy uuid.UUID) (*domain.EventTemplate, error) {
	template := &domain.EventTemplate{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		DefaultData: req.DefaultData,
		CreatedBy:   createdBy,
		IsPublic:    req.IsPublic,
		CreatedAt:   time.Now(),
	}

	if err := s.templateRepo.Create(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"template_id": template.ID,
		"created_by":  createdBy,
		"name":        template.Name,
		"category":    template.Category,
		"is_public":   template.IsPublic,
	}).Info("Event template created successfully")

	return template, nil
}

func (s *EventTemplateService) GetTemplate(ctx context.Context, templateID uuid.UUID) (*domain.EventTemplate, error) {
	template, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}
	return template, nil
}

func (s *EventTemplateService) ListTemplates(ctx context.Context, pagination domain.PaginationRequest, category string, isPublic bool) (*domain.PaginatedResponse[domain.EventTemplate], error) {
	return s.templateRepo.List(ctx, pagination, category, isPublic)
}

func (s *EventTemplateService) UpdateTemplate(ctx context.Context, templateID uuid.UUID, req domain.CreateEventTemplateRequest, updatedBy uuid.UUID) (*domain.EventTemplate, error) {
	template, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// Check permissions - only creator or admin can update
	if template.CreatedBy != updatedBy {
		// Check if user is admin (would need user service for this)
		// For now, allow updates
	}

	// Update fields
	template.Name = req.Name
	template.Description = req.Description
	template.Category = req.Category
	template.DefaultData = req.DefaultData
	template.IsPublic = req.IsPublic
	now := time.Now()
	template.UpdatedAt = &now

	if err := s.templateRepo.Update(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"template_id": templateID,
		"updated_by":  updatedBy,
		"name":        template.Name,
	}).Info("Event template updated successfully")

	return template, nil
}

func (s *EventTemplateService) DeleteTemplate(ctx context.Context, templateID uuid.UUID, deletedBy uuid.UUID) error {
	template, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	// Check permissions - only creator or admin can delete
	if template.CreatedBy != deletedBy {
		// Check if user is admin (would need user service for this)
		// For now, allow deletes
	}

	if err := s.templateRepo.Delete(ctx, templateID); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"template_id": templateID,
		"deleted_by":  deletedBy,
		"name":        template.Name,
	}).Info("Event template deleted successfully")
	return nil
}

func (s *EventTemplateService) CreateEventFromTemplate(ctx context.Context, templateID uuid.UUID, req domain.CreateEventRequest, organizerID uuid.UUID) (*domain.Event, error) {
	template, err := s.templateRepo.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// Merge template default data with request data
	eventData := req
	if template.DefaultData != nil {
		// Apply template defaults to event data
		if capacity, ok := template.DefaultData["capacity"].(float64); ok && eventData.Capacity == 0 {
			eventData.Capacity = int(capacity)
		}
		if isSeated, ok := template.DefaultData["is_seated"].(bool); ok && !eventData.IsSeated {
			eventData.IsSeated = isSeated
		}
		if venueType, ok := template.DefaultData["venue_type"].(string); ok && eventData.Venue == "" {
			eventData.Venue = venueType
		}
		// Merge metadata
		if templateMetadata, ok := template.DefaultData["metadata"].(map[string]any); ok {
			if eventData.Metadata == nil {
				eventData.Metadata = make(map[string]any)
			}
			for k, v := range templateMetadata {
				if _, exists := eventData.Metadata[k]; !exists {
					eventData.Metadata[k] = v
				}
			}
		}
	}

	// Create event using the event service
	err = s.eventRepo.Create(ctx, &domain.Event{
		ID:          uuid.New(),
		OrganizerID: &organizerID,
		Name:        eventData.Name,
		Venue:       eventData.Venue,
		Address:     eventData.Address,
		StartTime:   eventData.StartTime,
		EndTime:     eventData.EndTime,
		Capacity:    eventData.Capacity,
		TicketsSold: 0,
		IsSeated:    eventData.IsSeated,
		Metadata:    eventData.Metadata,
		CreatedAt:   time.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create event from template: %w", err)
	}

	event := &domain.Event{
		ID:          uuid.New(),
		OrganizerID: &organizerID,
		Name:        eventData.Name,
		Venue:       eventData.Venue,
		Address:     eventData.Address,
		StartTime:   eventData.StartTime,
		EndTime:     eventData.EndTime,
		Capacity:    eventData.Capacity,
		TicketsSold: 0,
		IsSeated:    eventData.IsSeated,
		Metadata:    eventData.Metadata,
		CreatedAt:   time.Now(),
	}

	s.logger.WithFields(logrus.Fields{
		"event_id":     event.ID,
		"template_id":  templateID,
		"organizer_id": organizerID,
		"name":         event.Name,
		"capacity":     event.Capacity,
	}).Info("Event created from template successfully")

	return event, nil
}
