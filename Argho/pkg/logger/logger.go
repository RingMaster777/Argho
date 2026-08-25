package logger

import (
	"log/slog"
	"os"
)

// Logger wraps slog.Logger for structured logging
type Logger struct {
	*slog.Logger
}

// New creates a new structured logger
func New(env string) *Logger {
	var handler slog.Handler

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	return &Logger{
		Logger: slog.New(handler),
	}
}

// WithContext returns a logger with context attributes
func (l *Logger) WithContext(attrs ...slog.Attr) *Logger {
	anyAttrs := make([]any, len(attrs))
	for i, attr := range attrs {
		anyAttrs[i] = attr
	}
	return &Logger{
		Logger: l.Logger.With(anyAttrs...),
	}
}

// InfoRequest logs an info level request
func (l *Logger) InfoRequest(msg string, attrs ...slog.Attr) {
	l.LogAttrs(nil, slog.LevelInfo, msg, attrs...)
}

// ErrorRequest logs an error level request
func (l *Logger) ErrorRequest(msg string, err error, attrs ...slog.Attr) {
	attrs = append(attrs, slog.Any("error", err))
	l.LogAttrs(nil, slog.LevelError, msg, attrs...)
}

// DebugRequest logs a debug level request
func (l *Logger) DebugRequest(msg string, attrs ...slog.Attr) {
	l.LogAttrs(nil, slog.LevelDebug, msg, attrs...)
}

// WarnRequest logs a warn level request
func (l *Logger) WarnRequest(msg string, attrs ...slog.Attr) {
	l.LogAttrs(nil, slog.LevelWarn, msg, attrs...)
}
