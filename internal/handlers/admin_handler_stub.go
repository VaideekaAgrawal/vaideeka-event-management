package handlers

import (
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type AdminHandler struct {
	userService       *services.UserService
	eventService      *services.EventService
	analyticsService  *services.AnalyticsService
	templateService   *services.EventTemplateService
	exportService     *services.ExportService
	auditService      *services.AuditService
	logger            *logrus.Logger
}

func NewAdminHandler(
	userService *services.UserService,
	eventService *services.EventService,
	analyticsService *services.AnalyticsService,
	templateService *services.EventTemplateService,
	exportService *services.ExportService,
	auditService *services.AuditService,
	logger *logrus.Logger,
) *AdminHandler {
	return &AdminHandler{
		userService:      userService,
		eventService:     eventService,
		analyticsService: analyticsService,
		templateService:  templateService,
		exportService:    exportService,
		auditService:     auditService,
		logger:           logger,
	}
}

// Bulk Operations for Events
func (h *AdminHandler) BulkEventOperation(c *gin.Context) {
	var req domain.BulkEventOperation
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	// Validate admin permissions
	if !h.isAdmin(c) {
		ForbiddenResponse(c, "Admin access required")
		return
	}

	result := h.processBulkEventOperation(c.Request.Context(), req)
	SuccessResponse(c, result)
}

// Bulk Operations for Users
func (h *AdminHandler) BulkUserOperation(c *gin.Context) {
	var req domain.BulkUserOperation
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	// Validate admin permissions
	if !h.isAdmin(c) {
		ForbiddenResponse(c, "Admin access required")
		return
	}

	result := h.processBulkUserOperation(c.Request.Context(), req)
	SuccessResponse(c, result)
}

// Event Templates Management
func (h *AdminHandler) CreateEventTemplate(c *gin.Context) {
	var req domain.CreateEventTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	template, err := h.templateService.CreateTemplate(c.Request.Context(), req, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	CreatedResponse(c, template)
}

func (h *AdminHandler) ListEventTemplates(c *gin.Context) {
	page := 1
	pageSize := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	category := c.Query("category")
	isPublic := c.Query("is_public") == "true"

	templates, err := h.templateService.ListTemplates(c.Request.Context(), domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	}, category, isPublic)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, templates)
}

func (h *AdminHandler) GetEventTemplate(c *gin.Context) {
	templateIDStr := c.Param("id")
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	template, err := h.templateService.GetTemplate(c.Request.Context(), templateID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, template)
}

func (h *AdminHandler) UpdateEventTemplate(c *gin.Context) {
	templateIDStr := c.Param("id")
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	var req domain.CreateEventTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	template, err := h.templateService.UpdateTemplate(c.Request.Context(), templateID, req, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, template)
}

func (h *AdminHandler) DeleteEventTemplate(c *gin.Context) {
	templateIDStr := c.Param("id")
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	if err := h.templateService.DeleteTemplate(c.Request.Context(), templateID, userID); err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, gin.H{"message": "Template deleted successfully"})
}

func (h *AdminHandler) CreateEventFromTemplate(c *gin.Context) {
	templateIDStr := c.Param("id")
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	var req domain.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	organizerID := h.getUserID(c)
	event, err := h.templateService.CreateEventFromTemplate(c.Request.Context(), templateID, req, organizerID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	CreatedResponse(c, event)
}

// Advanced Analytics Dashboard
func (h *AdminHandler) GetAdvancedAnalytics(c *gin.Context) {
	var req domain.AdvancedAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	analytics, err := h.analyticsService.GetAdvancedAnalytics(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, analytics)
}

func (h *AdminHandler) GetAnalyticsDashboard(c *gin.Context) {
	dashboard, err := h.analyticsService.GetAnalyticsDashboard(c.Request.Context())
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, dashboard)
}

// Data Export Functionality
func (h *AdminHandler) CreateExportJob(c *gin.Context) {
	var req domain.ExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	exportJob, err := h.exportService.CreateExportJob(c.Request.Context(), req, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	CreatedResponse(c, exportJob)
}

func (h *AdminHandler) GetExportJob(c *gin.Context) {
	exportIDStr := c.Param("id")
	exportID, err := uuid.Parse(exportIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	exportJob, err := h.exportService.GetExportJob(c.Request.Context(), exportID, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, exportJob)
}

func (h *AdminHandler) ListExportJobs(c *gin.Context) {
	page := 1
	pageSize := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	userID := h.getUserID(c)
	exportJobs, err := h.exportService.ListExportJobs(c.Request.Context(), userID, domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, exportJobs)
}

func (h *AdminHandler) DownloadExport(c *gin.Context) {
	exportIDStr := c.Param("id")
	exportID, err := uuid.Parse(exportIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	userID := h.getUserID(c)
	filePath, err := h.exportService.GetExportFile(c.Request.Context(), exportID, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	c.File(filePath)
}

// Enhanced User Management
func (h *AdminHandler) ListUsers(c *gin.Context) {
	page := 1
	pageSize := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	users, err := h.userService.ListUsers(c.Request.Context(), domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, users)
}

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	var req struct {
		Role   string `json:"role" validate:"required,oneof=admin organizer user moderator"`
		Status string `json:"status,omitempty" validate:"omitempty,oneof=active inactive suspended banned"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}

	// Get existing user
	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	// Update role and status
	user.Role = domain.UserRole(req.Role)
	if req.Status != "" {
		user.Status = domain.UserStatus(req.Status)
	}

	// Update user in database
	err = h.userService.UpdateUser(c.Request.Context(), user)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	// Log audit trail
	updaterID := h.getUserID(c)
	oldValues := map[string]any{"role": string(user.Role), "status": string(user.Status)}
	newValues := map[string]any{"role": req.Role, "status": req.Status}
	h.auditService.LogUserAction(c.Request.Context(), &updaterID, "UPDATE_USER_ROLE", userID, oldValues, newValues, c.ClientIP(), c.GetHeader("User-Agent"))

	h.logger.WithFields(logrus.Fields{
		"user_id":      userID,
		"new_role":     req.Role,
		"new_status":   req.Status,
		"updated_by":   updaterID,
	}).Info("User role and status updated successfully")

	SuccessResponse(c, user)
}

// Audit Logs
func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
	page := 1
	pageSize := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	resourceType := c.Query("resource_type")
	userIDStr := c.Query("user_id")
	var userID *uuid.UUID
	if userIDStr != "" {
		if parsedID, err := uuid.Parse(userIDStr); err == nil {
			userID = &parsedID
		}
	}

	auditLogs, err := h.auditService.GetAuditLogs(c.Request.Context(), domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	}, resourceType, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	PaginatedSuccessResponse(c, auditLogs)
}

// Bulk operation processing methods
func (h *AdminHandler) processBulkEventOperation(ctx context.Context, req domain.BulkEventOperation) *domain.BulkOperationResponse {
	result := &domain.BulkOperationResponse{
		SuccessCount: 0,
		FailureCount: 0,
		Errors:       []string{},
		Results:      []domain.BulkOperationResult{},
	}

	for _, eventIDStr := range req.EventIDs {
		eventID, err := uuid.Parse(eventIDStr)
		if err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, fmt.Sprintf("Invalid event ID %s: %v", eventIDStr, err))
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:    eventIDStr,
				Error: fmt.Sprintf("Invalid event ID: %v", err),
			})
			continue
		}

		var operationErr error
		switch req.Operation {
		case "update":
			operationErr = h.bulkUpdateEvent(ctx, eventID, req.Data)
		case "delete":
			operationErr = h.bulkDeleteEvent(ctx, eventID)
		default:
			operationErr = fmt.Errorf("unsupported operation: %s", req.Operation)
		}

		if operationErr != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to %s event %s: %v", req.Operation, eventIDStr, operationErr))
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:    eventIDStr,
				Error: operationErr.Error(),
			})
		} else {
			result.SuccessCount++
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:      eventIDStr,
				Success: true,
			})
		}
	}

	return result
}

func (h *AdminHandler) processBulkUserOperation(ctx context.Context, req domain.BulkUserOperation) *domain.BulkOperationResponse {
	result := &domain.BulkOperationResponse{
		SuccessCount: 0,
		FailureCount: 0,
		Errors:       []string{},
		Results:      []domain.BulkOperationResult{},
	}

	for _, userIDStr := range req.UserIDs {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, fmt.Sprintf("Invalid user ID %s: %v", userIDStr, err))
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:    userIDStr,
				Error: fmt.Sprintf("Invalid user ID: %v", err),
			})
			continue
		}

		var operationErr error
		switch req.Operation {
		case "update":
			operationErr = h.bulkUpdateUser(ctx, userID, req.Data)
		case "delete":
			operationErr = h.bulkDeleteUser(ctx, userID)
		case "suspend":
			operationErr = h.bulkSuspendUser(ctx, userID)
		case "activate":
			operationErr = h.bulkActivateUser(ctx, userID)
		default:
			operationErr = fmt.Errorf("unsupported operation: %s", req.Operation)
		}

		if operationErr != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to %s user %s: %v", req.Operation, userIDStr, operationErr))
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:    userIDStr,
				Error: operationErr.Error(),
			})
		} else {
			result.SuccessCount++
			result.Results = append(result.Results, domain.BulkOperationResult{
				ID:      userIDStr,
				Success: true,
			})
		}
	}

	return result
}

func (h *AdminHandler) bulkUpdateEvent(ctx context.Context, eventID uuid.UUID, data map[string]any) error {
	event, err := h.eventService.GetEvent(ctx, eventID)
	if err != nil {
		return fmt.Errorf("failed to get event: %w", err)
	}

	// Update fields from data
	if name, ok := data["name"].(string); ok {
		event.Name = name
	}
	if venue, ok := data["venue"].(string); ok {
		event.Venue = venue
	}
	if capacity, ok := data["capacity"].(float64); ok {
		event.Capacity = int(capacity)
	}
	if metadata, ok := data["metadata"].(map[string]any); ok {
		event.Metadata = metadata
	}

	// Use event service to update
	_, err = h.eventService.UpdateEvent(ctx, eventID, domain.UpdateEventRequest{
		Name:     &event.Name,
		Venue:    &event.Venue,
		Capacity: &event.Capacity,
		Metadata: event.Metadata,
	}, nil)

	return err
}

func (h *AdminHandler) bulkDeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	return h.eventService.DeleteEvent(ctx, eventID, nil)
}

func (h *AdminHandler) bulkUpdateUser(ctx context.Context, userID uuid.UUID, data map[string]any) error {
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Update fields from data
	if name, ok := data["name"].(string); ok {
		user.Name = name
	}
	if phone, ok := data["phone"].(string); ok {
		user.Phone = phone
	}
	if metadata, ok := data["metadata"].(map[string]any); ok {
		user.Metadata = metadata
	}

	return h.userService.UpdateUser(ctx, user)
}

func (h *AdminHandler) bulkDeleteUser(ctx context.Context, userID uuid.UUID) error {
	return h.userService.DeleteUser(ctx, userID)
}

func (h *AdminHandler) bulkSuspendUser(ctx context.Context, userID uuid.UUID) error {
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	user.Status = domain.UserStatusSuspended
	return h.userService.UpdateUser(ctx, user)
}

func (h *AdminHandler) bulkActivateUser(ctx context.Context, userID uuid.UUID) error {
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	user.Status = domain.UserStatusActive
	return h.userService.UpdateUser(ctx, user)
}

// Helper functions
func (h *AdminHandler) isAdmin(c *gin.Context) bool {
	userRoleInterface, exists := c.Get("user_role")
	if !exists {
		return false
	}
	userRole, ok := userRoleInterface.(string)
	if !ok {
		return false
	}
	return userRole == "admin"
}

func (h *AdminHandler) getUserID(c *gin.Context) uuid.UUID {
	userIDInterface, _ := c.Get("user_id")
	return userIDInterface.(uuid.UUID)
}

// Quick CSV export endpoint
func (h *AdminHandler) QuickExportCSV(c *gin.Context) {
	dataType := c.Query("data_type")
	if dataType == "" {
		dataType = "events"
	}

	// This is a simplified CSV export for quick access
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_export_%s.csv", dataType, time.Now().Format("20060102_150405")))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	switch dataType {
	case "events":
		writer.Write([]string{"ID", "Name", "Venue", "Capacity", "Tickets Sold", "Created At"})
		writer.Write([]string{"sample-id", "Sample Event", "Sample Venue", "100", "50", time.Now().Format(time.RFC3339)})
	case "users":
		writer.Write([]string{"ID", "Name", "Email", "Role", "Status", "Created At"})
		writer.Write([]string{"sample-id", "Sample User", "user@example.com", "user", "active", time.Now().Format(time.RFC3339)})
	case "bookings":
		writer.Write([]string{"ID", "User ID", "Event ID", "Quantity", "Status", "Created At"})
		writer.Write([]string{"sample-id", "user-id", "event-id", "2", "active", time.Now().Format(time.RFC3339)})
	default:
		writer.Write([]string{"Error", "Invalid data type"})
	}
}
