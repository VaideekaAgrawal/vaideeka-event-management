package middleware
import (
	"errors"
	"fmt"
	"strings"
	"time"
	"evently/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type AuthMiddleware struct {
	jwtSecret string
	logger    *logrus.Logger
}
func NewAuthMiddleware(jwtSecret string, logger *logrus.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: jwtSecret,
		logger:    logger,
	}
}
type Claims struct {
	UserID      uuid.UUID `json:"user_id"`
	Email       string    `json:"email"`
	IsOrganizer bool      `json:"is_organizer"`
	Role        string    `json:"role"`
	jwt.RegisteredClaims
}
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := m.extractToken(c)
		if token == "" {
			c.JSON(401, gin.H{
				"success": false,
				"error":   "Authorization token required",
				"code":    domain.ErrorCodeUnauthorized,
			})
			c.Abort()
			return
		}
		claims, err := m.validateToken(token)
		if err != nil {
			m.logger.WithError(err).Warn("Invalid JWT token")
			c.JSON(401, gin.H{
				"success": false,
				"error":   "Invalid or expired token",
				"code":    domain.ErrorCodeUnauthorized,
			})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("is_organizer", claims.IsOrganizer)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := m.extractToken(c)
		if token != "" {
			claims, err := m.validateToken(token)
			if err == nil {
				c.Set("user_id", claims.UserID)
				c.Set("email", claims.Email)
				c.Set("is_organizer", claims.IsOrganizer)
			}
		}
		c.Next()
	}
}
func (m *AuthMiddleware) RequireOrganizer() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.RequireAuth()(c)
		if c.IsAborted() {
			return
		}
		isOrganizerInterface, exists := c.Get("is_organizer")
		if !exists {
			c.JSON(403, gin.H{
				"success": false,
				"error":   "Organizer access required",
				"code":    domain.ErrorCodeForbidden,
			})
			c.Abort()
			return
		}
		isOrganizer, ok := isOrganizerInterface.(bool)
		if !ok || !isOrganizer {
			c.JSON(403, gin.H{
				"success": false,
				"error":   "Organizer access required",
				"code":    domain.ErrorCodeForbidden,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
func (m *AuthMiddleware) extractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(authHeader, "Bearer ")
}
func (m *AuthMiddleware) validateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(m.jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
func (m *AuthMiddleware) RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoleInterface, exists := c.Get("user_role")
		if !exists {
			c.JSON(403, gin.H{
				"success": false,
				"error":   "Role not found in context",
				"code":    domain.ErrorCodeForbidden,
			})
			c.Abort()
			return
		}

		userRole, ok := userRoleInterface.(string)
		if !ok {
			c.JSON(403, gin.H{
				"success": false,
				"error":   "Invalid role in context",
				"code":    domain.ErrorCodeForbidden,
			})
			c.Abort()
			return
		}

		// Admin has access to everything
		if userRole == "admin" {
			c.Next()
			return
		}

		// Check specific role
		if userRole != requiredRole {
			c.JSON(403, gin.H{
				"success": false,
				"error":   fmt.Sprintf("Required role: %s, but user has role: %s", requiredRole, userRole),
				"code":    domain.ErrorCodeForbidden,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) GenerateToken(userID uuid.UUID, email string, isOrganizer bool) (string, error) {
	role := "user"
	if isOrganizer {
		role = "organizer"
	}
	
	claims := Claims{
		UserID:      userID,
		Email:       email,
		IsOrganizer: isOrganizer,
		Role:        role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), 
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "evently-api",
			Subject:   userID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.jwtSecret))
}
