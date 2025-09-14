package handlers
import (
	"strconv"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type WaitlistHandler struct {
	waitlistService *services.WaitlistService
	logger          *logrus.Logger
}
func NewWaitlistHandler(waitlistService *services.WaitlistService, logger *logrus.Logger) *WaitlistHandler {
	return &WaitlistHandler{
		waitlistService: waitlistService,
		logger:          logger,
	}
}
func (h *WaitlistHandler) JoinWaitlist(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var req domain.WaitlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		UnauthorizedResponse(c, "User ID not found in context")
		return
	}
	userID, ok := userIDInterface.(uuid.UUID)
	if !ok {
		UnauthorizedResponse(c, "Invalid user ID in context")
		return
	}
	entry, err := h.waitlistService.JoinWaitlist(c.Request.Context(), req, userID, eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	CreatedResponse(c, entry)
}
func (h *WaitlistHandler) LeaveWaitlist(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		UnauthorizedResponse(c, "User ID not found in context")
		return
	}
	userID, ok := userIDInterface.(uuid.UUID)
	if !ok {
		UnauthorizedResponse(c, "Invalid user ID in context")
		return
	}
	err = h.waitlistService.LeaveWaitlist(c.Request.Context(), userID, eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{"message": "Left waitlist successfully"})
}
func (h *WaitlistHandler) GetWaitlistStatus(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		UnauthorizedResponse(c, "User ID not found in context")
		return
	}
	userID, ok := userIDInterface.(uuid.UUID)
	if !ok {
		UnauthorizedResponse(c, "Invalid user ID in context")
		return
	}
	entry, err := h.waitlistService.GetWaitlistStatus(c.Request.Context(), userID, eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	if entry == nil {
		SuccessResponse(c, gin.H{"on_waitlist": false})
		return
	}
	position, err := h.waitlistService.GetWaitlistPosition(c.Request.Context(), userID, eventID)
	if err != nil {
		h.logger.WithError(err).Warn("Failed to get waitlist position")
		position = -1 
	}
	SuccessResponse(c, gin.H{
		"on_waitlist":    true,
		"entry":          entry,
		"position":       position,
	})
}
func (h *WaitlistHandler) GetEventWaitlist(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var req domain.PaginationRequest
	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = page
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			req.PageSize = pageSize
		}
	}
	waitlist, err := h.waitlistService.GetEventWaitlist(c.Request.Context(), eventID, req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, waitlist)
}
