package handlers
import (
	"strconv"
	"time"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type EventHandler struct {
	eventService *services.EventService
	logger       *logrus.Logger
}
func NewEventHandler(eventService *services.EventService, logger *logrus.Logger) *EventHandler {
	return &EventHandler{
		eventService: eventService,
		logger:       logger,
	}
}
func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req domain.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	organizerIDInterface, exists := c.Get("organizer_id")
	var organizerID *uuid.UUID
	if exists && organizerIDInterface != nil {
		if id, ok := organizerIDInterface.(uuid.UUID); ok {
			organizerID = &id
		}
	}
	event, err := h.eventService.CreateEvent(c.Request.Context(), req, organizerID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	CreatedResponse(c, event)
}
func (h *EventHandler) GetEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	event, err := h.eventService.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, event)
}
func (h *EventHandler) ListEvents(c *gin.Context) {
	var req domain.EventListRequest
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
	if fromStr := c.Query("from"); fromStr != "" {
		if from, err := time.Parse(time.RFC3339, fromStr); err == nil {
			req.From = &from
		}
	}
	if toStr := c.Query("to"); toStr != "" {
		if to, err := time.Parse(time.RFC3339, toStr); err == nil {
			req.To = &to
		}
	}
	if seatedStr := c.Query("is_seated"); seatedStr != "" {
		if seated, err := strconv.ParseBool(seatedStr); err == nil {
			req.IsSeated = &seated
		}
	}
	events, err := h.eventService.ListEvents(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, events)
}
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var req domain.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	organizerIDInterface, exists := c.Get("organizer_id")
	var organizerID *uuid.UUID
	if exists && organizerIDInterface != nil {
		if id, ok := organizerIDInterface.(uuid.UUID); ok {
			organizerID = &id
		}
	}
	event, err := h.eventService.UpdateEvent(c.Request.Context(), eventID, req, organizerID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, event)
}
func (h *EventHandler) DeleteEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	organizerIDInterface, exists := c.Get("organizer_id")
	var organizerID *uuid.UUID
	if exists && organizerIDInterface != nil {
		if id, ok := organizerIDInterface.(uuid.UUID); ok {
			organizerID = &id
		}
	}
	err = h.eventService.DeleteEvent(c.Request.Context(), eventID, organizerID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{"message": "Event deleted successfully"})
}
func (h *EventHandler) GetEventCapacity(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	capacity, sold, available, err := h.eventService.GetEventCapacity(c.Request.Context(), eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{
		"capacity":  capacity,
		"sold":      sold,
		"available": available,
	})
}
func (h *EventHandler) GetAvailableSeats(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	seats, err := h.eventService.GetAvailableSeats(c.Request.Context(), eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, seats)
}
func (h *EventHandler) GetEventsByOrganizer(c *gin.Context) {
	organizerIDStr := c.Param("id")
	organizerID, err := uuid.Parse(organizerIDStr)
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
	events, err := h.eventService.GetEventsByOrganizer(c.Request.Context(), organizerID, req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, events)
}
