package services

import (
	"context"
	"evently/internal/domain"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AuditService struct {
	auditRepo domain.AuditLogRepository
	logger    *logrus.Logger
}

func NewAuditService(auditRepo domain.AuditLogRepository, logger *logrus.Logger) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
		logger:    logger,
	}
}

func (s *AuditService) LogAction(ctx context.Context, auditLog *domain.AuditLog) error {
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.WithError(err).Error("Failed to create audit log")
		return err
	}

	s.logger.WithFields(logrus.Fields{
		"audit_id":      auditLog.ID,
		"user_id":       auditLog.UserID,
		"action":        auditLog.Action,
		"resource_type": auditLog.ResourceType,
		"resource_id":   auditLog.ResourceID,
	}).Info("Audit log created successfully")

	return nil
}

func (s *AuditService) LogEventAction(ctx context.Context, userID *uuid.UUID, action string, eventID uuid.UUID, oldValues, newValues map[string]any, ipAddress, userAgent string) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		Action:       action,
		ResourceType: "event",
		ResourceID:   &eventID,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	return s.LogAction(ctx, auditLog)
}

func (s *AuditService) LogBookingAction(ctx context.Context, userID *uuid.UUID, action string, bookingID uuid.UUID, oldValues, newValues map[string]any, ipAddress, userAgent string) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		Action:       action,
		ResourceType: "booking",
		ResourceID:   &bookingID,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	return s.LogAction(ctx, auditLog)
}

func (s *AuditService) LogUserAction(ctx context.Context, userID *uuid.UUID, action string, targetUserID uuid.UUID, oldValues, newValues map[string]any, ipAddress, userAgent string) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       userID,
		Action:       action,
		ResourceType: "user",
		ResourceID:   &targetUserID,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	return s.LogAction(ctx, auditLog)
}

func (s *AuditService) LogSystemAction(ctx context.Context, action string, resourceType string, resourceID *uuid.UUID, oldValues, newValues map[string]any, ipAddress, userAgent string) error {
	auditLog := &domain.AuditLog{
		ID:           uuid.New(),
		UserID:       nil, // System action
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		OldValues:    oldValues,
		NewValues:    newValues,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
	}

	return s.LogAction(ctx, auditLog)
}

func (s *AuditService) GetAuditLogs(ctx context.Context, pagination domain.PaginationRequest, resourceType string, userID *uuid.UUID) (*domain.PaginatedResponse[domain.AuditLog], error) {
	auditLogs, total, err := s.auditRepo.List(ctx, pagination, resourceType, userID)
	if err != nil {
		return nil, err
	}

	totalPages := GetTotalPages(total, pagination.PageSize)

	return &domain.PaginatedResponse[domain.AuditLog]{
		Data:       auditLogs,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func GetTotalPages(total int64, pageSize int) int {
	if pageSize <= 0 {
		return 1
	}
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}
