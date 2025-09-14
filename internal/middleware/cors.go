package middleware
import (
	"github.com/gin-gonic/gin"
	"github.com/rs/cors"
)
type CORSMiddleware struct{}
func NewCORSMiddleware() *CORSMiddleware {
	return &CORSMiddleware{}
}
func (m *CORSMiddleware) CORS() gin.HandlerFunc {
	corsConfig := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://localhost:8080",
			"http://localhost:8081",
			"https://evently.app",
			"https://www.evently.app",
		},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
			"PATCH",
		},
		AllowedHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Request-ID",
			"X-Requested-With",
		},
		ExposedHeaders: []string{
			"X-RateLimit-Limit",
			"X-RateLimit-Remaining",
			"X-RateLimit-Reset",
			"X-Request-ID",
		},
		AllowCredentials: true,
		MaxAge:           86400, 
	})
	return func(c *gin.Context) {
		corsConfig.HandlerFunc(c.Writer, c.Request)
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
