package logging

import (
	"context"
	"log/slog"
	"os"
)

// Standard field names
const (
	FieldRequestID  = "request_id"
	FieldUserID     = "user_id"
	FieldIncidentID = "incident_id"
	FieldComponent  = "component"
)

// Context keys
type ctxKey string

const (
	ctxRequestID  ctxKey = "request_id"
	ctxUserID     ctxKey = "user_id"
	ctxIncidentID ctxKey = "incident_id"
)

// New creates a configured logger.
func New(env, level string) *slog.Logger {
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
		Level:     logLevel,
		AddSource: env != "production",
	}

	var handler slog.Handler
	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	handler = &contextHandler{inner: handler}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return logger
}

type contextHandler struct {
	inner slog.Handler
}

func (h *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *contextHandler) Handle(ctx context.Context, record slog.Record) error {
	if v, ok := ctx.Value(ctxRequestID).(string); ok && v != "" {
		record.AddAttrs(slog.String(FieldRequestID, v))
	}
	return h.inner.Handle(ctx, record)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{inner: h.inner.WithGroup(name)}
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID, id)
}

func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxRequestID).(string); ok {
		return v
	}
	return ""
}
