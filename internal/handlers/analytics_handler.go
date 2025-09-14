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
type AnalyticsHandler struct {
	analyticsService *services.AnalyticsService
	logger           *logrus.Logger
}
func NewAnalyticsHandler(analyticsService *services.AnalyticsService, logger *logrus.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
		logger:           logger,
	}
}
func (h *AnalyticsHandler) GetAnalytics(c *gin.Context) {
	var from, to time.Time
	var err error
	fromStr := c.Query("from")
	if fromStr == "" {
		from = time.Now().AddDate(0, 0, -30)
	} else {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	toStr := c.Query("to")
	if toStr == "" {
		to = time.Now()
	} else {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	analytics, err := h.analyticsService.GetAnalytics(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, analytics)
}
func (h *AnalyticsHandler) GetEventAnalytics(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var from, to time.Time
	fromStr := c.Query("from")
	if fromStr == "" {
		from = time.Now().AddDate(0, 0, -30)
	} else {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	toStr := c.Query("to")
	if toStr == "" {
		to = time.Now()
	} else {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	analytics, err := h.analyticsService.GetEventAnalytics(c.Request.Context(), eventID, from, to)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, analytics)
}
func (h *AnalyticsHandler) GetEventBookings(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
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
	bookings, err := h.analyticsService.GetEventBookings(c.Request.Context(), eventID, domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, bookings)
}
func (h *AnalyticsHandler) GetBookingAuditTrail(c *gin.Context) {
	bookingIDStr := c.Param("id")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	auditTrail, err := h.analyticsService.GetBookingAuditTrail(c.Request.Context(), bookingID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, auditTrail)
}
func (h *AnalyticsHandler) GetEventAuditTrail(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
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
	auditTrail, err := h.analyticsService.GetEventAuditTrail(c.Request.Context(), eventID, domain.PaginationRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, auditTrail)
}
func (h *AnalyticsHandler) GetMostPopularEvents(c *gin.Context) {
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	events, err := h.analyticsService.GetMostPopularEvents(c.Request.Context(), limit)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, events)
}
func (h *AnalyticsHandler) GetRevenueAnalytics(c *gin.Context) {
	var from, to time.Time
	var err error
	fromStr := c.Query("from")
	if fromStr == "" {
		from = time.Now().AddDate(0, 0, -30)
	} else {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	toStr := c.Query("to")
	if toStr == "" {
		to = time.Now()
	} else {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			ValidationErrorResponse(c, err)
			return
		}
	}
	totalRevenue, averageRevenue, err := h.analyticsService.GetRevenueAnalytics(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{
		"total_revenue":   totalRevenue,
		"average_revenue": averageRevenue,
		"period": gin.H{
			"from": from,
			"to":   to,
		},
	})
}
