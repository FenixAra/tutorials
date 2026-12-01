// Package logging sets up slog for the service.
package logging

import (
	"context"
	"io"
	"log/slog"
	"strings"
)

// Level can be changed while the service runs.
var Level = new(slog.LevelVar)

var sensitive = map[string]bool{
	"password": true, "token": true, "authorization": true,
	"secret": true, "api_key": true, "cookie": true,
}

func redact(groups []string, a slog.Attr) slog.Attr {
	if sensitive[strings.ToLower(a.Key)] {
		return slog.String(a.Key, "[REDACTED]")
	}
	return a
}

// New builds the logger from config values (LOG_LEVEL, LOG_FORMAT).
func New(w io.Writer, level, format string) *slog.Logger {
	if err := Level.UnmarshalText([]byte(level)); err != nil {
		Level.Set(slog.LevelInfo)
	}
	opts := &slog.HandlerOptions{Level: Level, ReplaceAttr: redact}

	var h slog.Handler
	if format == "text" {
		h = slog.NewTextHandler(w, opts)
	} else {
		h = slog.NewJSONHandler(w, opts)
	}
	return slog.New(contextHandler{h})
}

// Secret is a string that never shows up in logs.
type Secret string

func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

type ctxKey struct{}

// WithRequestID stores the request ID in the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// contextHandler adds request_id from the context to every record.
type contextHandler struct{ slog.Handler }

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := RequestID(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{h.Handler.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{h.Handler.WithGroup(name)}
}
