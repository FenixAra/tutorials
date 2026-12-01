package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, "info", "json")

	ctx := WithRequestID(context.Background(), "r-1")
	log.InfoContext(ctx, "login", "user", "aravind", "password", "hunter2",
		"key", Secret("sk_live_123"))

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line["password"] != "[REDACTED]" || line["key"] != "[REDACTED]" {
		t.Errorf("secret leaked: %s", buf.String())
	}
	if line["request_id"] != "r-1" {
		t.Errorf("request_id = %v", line["request_id"])
	}
	if strings.Contains(buf.String(), "hunter2") || strings.Contains(buf.String(), "sk_live") {
		t.Errorf("secret value found in output: %s", buf.String())
	}
}

func TestLevel(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf, "warn", "json")
	log.Info("hidden")
	if buf.Len() != 0 {
		t.Fatalf("info logged at warn level: %s", buf.String())
	}
	Level.Set(slog.LevelDebug)
	log.Debug("visible now")
	if !strings.Contains(buf.String(), "visible now") {
		t.Fatal("debug not logged after level change")
	}
}
