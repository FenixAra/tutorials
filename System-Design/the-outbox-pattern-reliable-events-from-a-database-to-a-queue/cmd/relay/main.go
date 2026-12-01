// The relay process: reads the outbox and sends to SQS. Compiled and vetted
// for the post, not run against a real AWS account.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"example.com/outbox/outbox"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}
	pub := &outbox.SQSPublisher{
		Client:   sqs.NewFromConfig(cfg),
		QueueURL: os.Getenv("QUEUE_URL"),
	}
	log.Println("relay started")
	if err := outbox.Run(ctx, db, pub); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
	log.Println("relay stopped")
}
