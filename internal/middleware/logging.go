package middleware
import (
	"time"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)
type LoggingMiddleware struct {
	logger *logrus.Logger
}
func NewLoggingMiddleware(logger *logrus.Logger) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: logger,
	}
}
func (m *LoggingMiddleware) Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		entry := m.logger.WithFields(logrus.Fields{
			"timestamp":   param.TimeStamp.Format(time.RFC3339),
			"status":      param.StatusCode,
			"latency":     param.Latency,
			"client_ip":   param.ClientIP,
			"method":      param.Method,
			"path":        param.Path,
			"user_agent":  param.Request.UserAgent(),
			"error":       param.ErrorMessage,
			"body_size":   param.BodySize,
		})
		if userID, exists := param.Keys["user_id"]; exists {
			entry = entry.WithField("user_id", userID)
		}
		if requestID, exists := param.Keys["request_id"]; exists {
			entry = entry.WithField("request_id", requestID)
		}
		switch {
		case param.StatusCode >= 500:
			entry.Error("HTTP request")
		case param.StatusCode >= 400:
			entry.Warn("HTTP request")
		default:
			entry.Info("HTTP request")
		}
		return ""
	})
}
func (m *LoggingMiddleware) RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		c.Next()
	}
}
func generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
func (m *LoggingMiddleware) ErrorLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			entry := m.logger.WithFields(logrus.Fields{
				"method":     c.Request.Method,
				"path":       c.Request.URL.Path,
				"status":     c.Writer.Status(),
				"client_ip":  c.ClientIP(),
				"user_agent": c.Request.UserAgent(),
			})
			if userID, exists := c.Get("user_id"); exists {
				entry = entry.WithField("user_id", userID)
			}
			if requestID, exists := c.Get("request_id"); exists {
				entry = entry.WithField("request_id", requestID)
			}
			for _, err := range c.Errors {
				entry.WithError(err.Err).Error("Request error")
			}
		}
	}
}
