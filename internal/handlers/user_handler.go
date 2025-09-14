package handlers
import (
	"strconv"
	"evently/internal/domain"
	"evently/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type UserHandler struct {
	userService *services.UserService
	logger      *logrus.Logger
}
func NewUserHandler(userService *services.UserService, logger *logrus.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user domain.User
	if err := c.ShouldBindJSON(&user); err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	err := h.userService.CreateUser(c.Request.Context(), &user)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	CreatedResponse(c, user)
}
func (h *UserHandler) GetUser(c *gin.Context) {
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
		ForbiddenResponse(c, "You can only view your own profile")
		return
	}
	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, user)
}
func (h *UserHandler) UpdateUser(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	var user domain.User
	if err := c.ShouldBindJSON(&user); err != nil {
		ValidationErrorResponse(c, err)
		return
	}
	user.ID = userID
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
		ForbiddenResponse(c, "You can only update your own profile")
		return
	}
	err = h.userService.UpdateUser(c.Request.Context(), &user)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, user)
}
func (h *UserHandler) DeleteUser(c *gin.Context) {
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
		ForbiddenResponse(c, "You can only delete your own account")
		return
	}
	err = h.userService.DeleteUser(c.Request.Context(), userID)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	SuccessResponse(c, gin.H{"message": "User deleted successfully"})
}
func (h *UserHandler) ListUsers(c *gin.Context) {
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
	users, err := h.userService.ListUsers(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, err)
		return
	}
	PaginatedSuccessResponse(c, users)
}
