package middleware
import (
	"context"
	"fmt"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)
type RateLimitMiddleware struct {
	redis  *redis.Client
	logger *logrus.Logger
}
func NewRateLimitMiddleware(redis *redis.Client, logger *logrus.Logger) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		redis:  redis,
		logger: logger,
	}
}
type RateLimitConfig struct {
	Requests int           
	Window   time.Duration 
	KeyFunc  func(*gin.Context) string 
}
func (m *RateLimitMiddleware) RateLimit(config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := config.KeyFunc(c)
		if key == "" {
			c.Next()
			return
		}
		allowed, err := m.isAllowed(c.Request.Context(), key, config.Requests, config.Window)
		if err != nil {
			m.logger.WithError(err).Error("Rate limit check failed")
			c.Next() 
			return
		}
		if !allowed {
			count, _ := m.getCurrentCount(c.Request.Context(), key)
			c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
			c.Header("X-RateLimit-Remaining", strconv.Itoa(max(0, config.Requests-int(count))))
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))
			c.JSON(429, gin.H{
				"success": false,
				"error":   "Rate limit exceeded",
				"code":    "TOO_MANY_REQUESTS",
				"details": map[string]interface{}{
					"limit":     config.Requests,
					"window":    config.Window.String(),
					"remaining": max(0, config.Requests-int(count)),
					"reset_at":  time.Now().Add(config.Window).Unix(),
				},
			})
			c.Abort()
			return
		}
		count, _ := m.getCurrentCount(c.Request.Context(), key)
		c.Header("X-RateLimit-Limit", strconv.Itoa(config.Requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(max(0, config.Requests-int(count))))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(config.Window).Unix(), 10))
		c.Next()
	}
}
func (m *RateLimitMiddleware) isAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	now := time.Now()
	windowStart := now.Add(-window)
	pipe := m.redis.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart.UnixNano(), 10))
	pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, redis.Z{
		Score:  float64(now.UnixNano()),
		Member: fmt.Sprintf("%d", now.UnixNano()),
	})
	pipe.Expire(ctx, key, window)
	results, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}
	count := results[1].(*redis.IntCmd).Val()
	return int(count) <= limit, nil
}
func (m *RateLimitMiddleware) getCurrentCount(ctx context.Context, key string) (int64, error) {
	now := time.Now()
	windowStart := now.Add(-time.Minute) 
	pipe := m.redis.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart.UnixNano(), 10))
	pipe.ZCard(ctx, key)
	results, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return results[1].(*redis.IntCmd).Val(), nil
}
func (m *RateLimitMiddleware) IPRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.RateLimit(RateLimitConfig{
		Requests: requests,
		Window:   window,
		KeyFunc: func(c *gin.Context) string {
			return fmt.Sprintf("rate_limit:ip:%s", c.ClientIP())
		},
	})
}
func (m *RateLimitMiddleware) UserRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.RateLimit(RateLimitConfig{
		Requests: requests,
		Window:   window,
		KeyFunc: func(c *gin.Context) string {
			userID, exists := c.Get("user_id")
			if !exists {
				return "" 
			}
			return fmt.Sprintf("rate_limit:user:%v", userID)
		},
	})
}
func (m *RateLimitMiddleware) EndpointRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.RateLimit(RateLimitConfig{
		Requests: requests,
		Window:   window,
		KeyFunc: func(c *gin.Context) string {
			return fmt.Sprintf("rate_limit:endpoint:%s:%s", c.Request.Method, c.FullPath())
		},
	})
}
func (m *RateLimitMiddleware) BookingRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.RateLimit(RateLimitConfig{
		Requests: requests,
		Window:   window,
		KeyFunc: func(c *gin.Context) string {
			userID, exists := c.Get("user_id")
			if !exists {
				return fmt.Sprintf("rate_limit:booking:ip:%s", c.ClientIP())
			}
			return fmt.Sprintf("rate_limit:booking:user:%v", userID)
		},
	})
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
