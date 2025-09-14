package handlers
import (
	"strconv"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type BookingHandler struct {
	bookingService *services.BookingService
	logger         *logrus.Logger
}
func NewBookingHandler(bookingService *services.BookingService, logger *logrus.Logger) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
		logger:         logger,
	}
}
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var req domain.BookingRequest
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
	booking, err := h.bookingService.CreateBooking(c.Request.Context(), req, userID, eventID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	CreatedResponse(c, booking)
}
func (h *BookingHandler) GetBooking(c *gin.Context) {
	bookingIDStr := c.Param("id")
	bookingID, err := uuid.Parse(bookingIDStr)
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
	booking, err := h.bookingService.GetBooking(c.Request.Context(), bookingID, userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, booking)
}
func (h *BookingHandler) GetUserBookings(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	requestingUserIDInterface, exists := c.Get("user_id")
	if !exists {
		UnauthorizedResponse(c, "User ID not found in context")
		return
	}
	requestingUserID, ok := requestingUserIDInterface.(uuid.UUID)
	if !ok {
		UnauthorizedResponse(c, "Invalid user ID in context")
		return
	}
	if userID != requestingUserID {
		ForbiddenResponse(c, "You can only view your own bookings")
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
	bookings, err := h.bookingService.GetUserBookings(c.Request.Context(), userID, req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, bookings)
}
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	bookingIDStr := c.Param("id")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var req domain.CancelBookingRequest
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
	err = h.bookingService.CancelBooking(c.Request.Context(), bookingID, userID, req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{"message": "Booking cancelled successfully"})
}
