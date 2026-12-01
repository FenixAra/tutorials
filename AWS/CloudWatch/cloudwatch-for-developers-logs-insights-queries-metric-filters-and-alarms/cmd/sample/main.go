// Command sample prints request log lines in the same shape as shorty's
// logRequests middleware (log/slog JSON handler), to show what CloudWatch
// receives from the awslogs driver.
package main

import (
	"log/slog"
	"os"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	log.Info("request", "method", "GET", "path", "/golang", "status", 302, "duration_ms", 3, "request_id", "9f1c2a7e")
	log.Info("request", "method", "POST", "path", "/links", "status", 503, "duration_ms", 2004, "request_id", "4be0d913")
	log.Error("create link failed", "err", "context deadline exceeded", "request_id", "4be0d913")
}
