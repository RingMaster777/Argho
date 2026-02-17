package middleware

import (
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/rashik-mahmud/argho/pkg/logger"
)

// LoggingMiddleware logs all HTTP requests
func LoggingMiddleware(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			log.InfoRequest(
				"HTTP request",
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.String("remote_addr", c.RealIP()),
			)

			err := next(c)

			log.InfoRequest(
				"HTTP response",
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.Int("status", c.Response().Status),
			)

			return err
		}
	}
}

// RecoveryMiddleware recovers from panics
func RecoveryMiddleware(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					log.ErrorRequest("panic recovered", nil, slog.Any("panic", r))
					c.JSON(500, map[string]string{
						"code":    "INTERNAL_ERROR",
						"message": "Internal server error",
					})
				}
			}()
			return next(c)
		}
	}
}
