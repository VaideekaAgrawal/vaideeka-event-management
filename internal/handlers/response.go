package handlers
import (
	"net/http"
	"evently/internal/domain"
	"github.com/gin-gonic/gin"
)
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    string      `json:"code,omitempty"`
}
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination struct {
		Page       int   `json:"page"`
		PageSize   int   `json:"page_size"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"total_pages"`
	} `json:"pagination"`
}
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}
func CreatedResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    data,
	})
}
func PaginatedSuccessResponse[T any](c *gin.Context, resp *domain.PaginatedResponse[T]) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    resp.Data,
		Pagination: struct {
			Page       int   `json:"page"`
			PageSize   int   `json:"page_size"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
		}{
			Page:       resp.Page,
			PageSize:   resp.PageSize,
			Total:      resp.Total,
			TotalPages: resp.TotalPages,
		},
	})
}
func ErrorResponse(c *gin.Context, err error) {
	statusCode := domain.GetHTTPStatus(err)
	errorCode := domain.GetErrorCode(err)
	switch err {
	case domain.ErrEventSoldOut:
		c.JSON(statusCode, Response{
			Success: false,
			Error:   err.Error(),
			Code:    errorCode,
			Data: map[string]interface{}{
				"waitlisted": true,
			},
		})
		return
	}
	c.JSON(statusCode, Response{
		Success: false,
		Error:   err.Error(),
		Code:    errorCode,
	})
}
func ValidationErrorResponse(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, Response{
		Success: false,
		Error:   "Validation failed",
		Code:    domain.ErrorCodeInvalidInput,
		Data: map[string]interface{}{
			"validation_error": err.Error(),
		},
	})
}
func NotFoundResponse(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeNotFound,
	})
}
func UnauthorizedResponse(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeUnauthorized,
	})
}
func ForbiddenResponse(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeForbidden,
	})
}
func ConflictResponse(c *gin.Context, message string) {
	c.JSON(http.StatusConflict, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeConflict,
	})
}
func TooManyRequestsResponse(c *gin.Context, message string) {
	c.JSON(http.StatusTooManyRequests, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeTooManyRequests,
	})
}
func InternalServerErrorResponse(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error:   message,
		Code:    domain.ErrorCodeInternalServer,
	})
}
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Version   string `json:"version"`
	Service   string `json:"service"`
}
func HealthCheckResponse(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Timestamp: "2024-01-01T00:00:00Z", 
		Version:   "1.0.0",
		Service:   "evently-api",
	})
}
