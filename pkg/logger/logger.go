package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/ctxhelper"
)

var defaultLogger *slog.Logger

// Init inicializa o logger global
func Init(level string) {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	defaultLogger = slog.New(handler)
}

// WithContext retorna um logger com o correlation_id do contexto
func WithContext(ctx context.Context) *slog.Logger {
	if defaultLogger == nil {
		Init("info")
	}

	correlationID := ctxhelper.GetCorrelationID(ctx)
	if correlationID != "" {
		return defaultLogger.With("correlation_id", correlationID)
	}

	return defaultLogger
}

// Info loga uma mensagem de nível info com o correlation_id
func Info(ctx context.Context, msg string, args ...any) {
	WithContext(ctx).Info(msg, args...)
}

// Error loga uma mensagem de erro com o correlation_id
func Error(ctx context.Context, msg string, args ...any) {
	WithContext(ctx).Error(msg, args...)
}

// Debug loga uma mensagem de debug com o correlation_id
func Debug(ctx context.Context, msg string, args ...any) {
	WithContext(ctx).Debug(msg, args...)
}

// Warn loga uma mensagem de warning com o correlation_id
func Warn(ctx context.Context, msg string, args ...any) {
	WithContext(ctx).Warn(msg, args...)
}
