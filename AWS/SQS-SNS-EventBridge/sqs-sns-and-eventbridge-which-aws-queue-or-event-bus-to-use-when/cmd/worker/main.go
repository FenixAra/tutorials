// Command worker reads click events from SQS and handles them.
//
//	QUEUE_URL=https://sqs.ap-south-1.amazonaws.com/111122223333/shorty-clicks go run ./cmd/worker
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/fenixara/shorty-events/internal/worker"
)

type click struct {
	Code string    `json:"code"`
	At   time.Time `json:"at"`
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Error("aws config", "err", err)
		os.Exit(1)
	}

	w := &worker.Worker{
		API:        sqs.NewFromConfig(cfg),
		QueueURL:   os.Getenv("QUEUE_URL"),
		Log:        log,
		Visibility: 60 * time.Second,
		Heartbeat:  20 * time.Second,
		WaitTime:   20 * time.Second,
		Handler: func(ctx context.Context, body string) error {
			var c click
			if err := json.Unmarshal([]byte(body), &c); err != nil {
				// A message we can never parse: let it go to the DLQ.
				return fmt.Errorf("bad message: %w", err)
			}
			log.Info("click", "code", c.Code, "at", c.At)
			return nil
		},
	}
	if err := w.Run(ctx); err != nil {
		log.Error("worker", "err", err)
		os.Exit(1)
	}
	log.Info("worker stopped")
}
