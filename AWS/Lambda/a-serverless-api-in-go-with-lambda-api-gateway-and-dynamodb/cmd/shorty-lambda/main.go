// Command shorty-lambda runs shorty's API as one Lambda function behind an
// API Gateway HTTP API. Build it as "bootstrap" for the provided.al2023 runtime.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/fenixara/shorty-lambda/internal/api"
	"github.com/fenixara/shorty-lambda/internal/store"
)

func main() {
	level := slog.LevelInfo
	_ = level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL")))
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	// Everything here runs once per cold start (the INIT phase).
	// Warm invocations reuse the client and its connections.
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Error("aws config", "err", err)
		os.Exit(1)
	}
	db := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if ep := os.Getenv("DDB_ENDPOINT"); ep != "" { // dynamodb-local, for testing only
			o.BaseEndpoint = aws.String(ep)
		}
	})

	h := &api.Handler{
		Links:   store.New(db, os.Getenv("TABLE_NAME")),
		BaseURL: os.Getenv("BASE_URL"),
		Log:     log,
		Now:     time.Now,
	}
	lambda.Start(h.Handle)
}
