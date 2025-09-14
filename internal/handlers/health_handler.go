package handlers
import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
)
type HealthHandler struct{}
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	HealthCheckResponse(c)
}
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "evently-api",
	})
}
func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "alive",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "evently-api",
	})
}
