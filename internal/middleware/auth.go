package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rashik-mahmud/argho/pkg/errors"
	"github.com/rashik-mahmud/argho/pkg/logger"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(secret string, log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip auth for public routes
		if isPublicRoute(c.Request.URL.Path, c.Request.Method) {
			c.Next()
			return
		}

		// Get token from header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.InfoRequest("missing authorization header", slog.String("path", c.Request.URL.Path))
			c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
				Code:    errors.ErrCodeUnauthorized,
				Message: "Missing authorization header",
			})
			c.Abort()
			return
		}

		// Extract token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
				Code:    errors.ErrCodeUnauthorized,
				Message: "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.NewUnauthorizedError("Invalid signing method")
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
				Code:    errors.ErrCodeUnauthorized,
				Message: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Store claims in context
		claims := token.Claims.(jwt.MapClaims)
		c.Set("user_id", claims["user_id"])
		c.Set("email", claims["email"])
		c.Set("role", claims["role"])

		c.Next()
	}
}

// isPublicRoute checks if the route is public
func isPublicRoute(path string, method string) bool {
	publicRoutes := map[string][]string{
		"/api/v1/auth/register": {"POST"},
		"/api/v1/auth/login":    {"POST"},
		"/api/v1/health":        {"GET"},
		"/api/v1/ready":         {"GET"},
		"/swagger":              {"GET"},
		"/api/openapi.yaml":     {"GET"},
	}

	if methods, exists := publicRoutes[path]; exists {
		for _, m := range methods {
			if m == method {
				return true
			}
		}
	}

	return false
}
