package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/rashik-mahmud/argho/pkg/errors"
	"github.com/rashik-mahmud/argho/pkg/logger"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(secret string, log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip auth for public routes
			if isPublicRoute(c.Request().URL.Path, c.Request().Method) {
				return next(c)
			}

			// Get token from header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				log.InfoRequest("missing authorization header", slog.String("path", c.Request().URL.Path))
				return c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
					Code:    errors.ErrCodeUnauthorized,
					Message: "Missing authorization header",
				})
			}

			// Extract token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
					Code:    errors.ErrCodeUnauthorized,
					Message: "Invalid authorization header format",
				})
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
				return c.JSON(http.StatusUnauthorized, errors.ErrorResponse{
					Code:    errors.ErrCodeUnauthorized,
					Message: "Invalid or expired token",
				})
			}

			// Store claims in context
			claims := token.Claims.(jwt.MapClaims)
			c.Set("user_id", claims["user_id"])
			c.Set("email", claims["email"])
			c.Set("role", claims["role"])

			return next(c)
		}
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
