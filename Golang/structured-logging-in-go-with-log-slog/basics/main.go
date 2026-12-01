package main

import (
	"log/slog"
	"os"
	"time"
)

func main() {
	// The default logger: text, Info and above.
	slog.Info("server starting", "port", 8080, "env", "dev")

	// A JSON logger.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("link created", "code", "abc", "target", "https://example.com/x")
	logger.Debug("you will not see this, default level is Info")

	// Typed attributes avoid the odd-number-of-args mistake.
	logger.Warn("slow query",
		slog.String("query", "get_link"),
		slog.Duration("took", 1250*time.Millisecond),
		slog.Int("rows", 1),
	)

	// With adds fields to every line from this logger.
	reqLog := logger.With("request_id", "r-123", "user_id", 42)
	reqLog.Info("redirect", "code", "abc")

	// Groups nest fields.
	reqLog.Error("db call failed",
		slog.Group("db", slog.String("op", "insert"), slog.Int("attempt", 3)),
		"err", "connection reset",
	)
}
