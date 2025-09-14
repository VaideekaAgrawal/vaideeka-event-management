package middleware
import (
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"runtime/debug"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)
type RecoveryMiddleware struct {
	logger *logrus.Logger
}
func NewRecoveryMiddleware(logger *logrus.Logger) *RecoveryMiddleware {
	return &RecoveryMiddleware{
		logger: logger,
	}
}
func (m *RecoveryMiddleware) Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						if strings.Contains(strings.ToLower(se.Error()), "broken pipe") ||
							strings.Contains(strings.ToLower(se.Error()), "connection reset by peer") {
							brokenPipe = true
						}
					}
				}
				entry := m.logger.WithFields(logrus.Fields{
					"error":   err,
					"method":  c.Request.Method,
					"path":    c.Request.URL.Path,
					"headers": c.Request.Header,
					"trace":   string(debug.Stack()),
				})
				if userID, exists := c.Get("user_id"); exists {
					entry = entry.WithField("user_id", userID)
				}
				if requestID, exists := c.Get("request_id"); exists {
					entry = entry.WithField("request_id", requestID)
				}
				if brokenPipe {
					entry.Error("Broken pipe error")
				} else {
					entry.Error("Panic recovered")
				}
				httpRequest, _ := httputil.DumpRequest(c.Request, false)
				m.logger.WithField("request", string(httpRequest)).Debug("Request dump")
				if brokenPipe {
					c.Error(err.(error)) 
					c.Abort()
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{
						"success": false,
						"error":   "Internal server error",
						"code":    "INTERNAL_SERVER_ERROR",
					})
				}
			}
		}()
		c.Next()
	}
}
