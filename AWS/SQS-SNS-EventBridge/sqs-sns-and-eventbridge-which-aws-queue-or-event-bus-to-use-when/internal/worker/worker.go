// Package worker is a small SQS consumer: long polling, a heartbeat that
// extends the visibility timeout while a message is being handled, and a
// growing back-off when the handler fails.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// API is the part of *sqs.Client the worker uses, so tests can fake it.
type API interface {
	ReceiveMessage(ctx context.Context, in *sqs.ReceiveMessageInput, opts ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error)
	DeleteMessage(ctx context.Context, in *sqs.DeleteMessageInput, opts ...func(*sqs.Options)) (*sqs.DeleteMessageOutput, error)
	ChangeMessageVisibility(ctx context.Context, in *sqs.ChangeMessageVisibilityInput, opts ...func(*sqs.Options)) (*sqs.ChangeMessageVisibilityOutput, error)
}

// Handler processes one message body. Return an error to retry it later.
type Handler func(ctx context.Context, body string) error

type Worker struct {
	API      API
	QueueURL string
	Handler  Handler
	Log      *slog.Logger

	// Visibility is what the heartbeat sets the timeout to; it runs every
	// Heartbeat. Keep Heartbeat well under Visibility.
	Visibility time.Duration
	Heartbeat  time.Duration
	WaitTime   time.Duration // long polling, max 20s
}

// Run receives until ctx is cancelled. Messages in flight are finished first.
func (w *Worker) Run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}
		out, err := w.API.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:                    aws.String(w.QueueURL),
			MaxNumberOfMessages:         10,
			WaitTimeSeconds:             int32(w.WaitTime / time.Second),
			MessageSystemAttributeNames: []types.MessageSystemAttributeName{types.MessageSystemAttributeNameApproximateReceiveCount},
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			w.Log.Error("receive failed", "err", err)
			time.Sleep(time.Second)
			continue
		}

		var wg sync.WaitGroup
		for _, m := range out.Messages {
			wg.Add(1)
			go func() {
				defer wg.Done()
				// Use a context that is not cancelled on shutdown, so a message
				// we started is finished and deleted.
				w.handle(context.WithoutCancel(ctx), m)
			}()
		}
		wg.Wait()
	}
}

func (w *Worker) handle(ctx context.Context, m types.Message) {
	hbCtx, stop := context.WithCancel(ctx)
	defer stop()
	go w.heartbeat(hbCtx, m.ReceiptHandle)

	err := w.Handler(ctx, aws.ToString(m.Body))
	stop()

	if err == nil {
		_, derr := w.API.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(w.QueueURL),
			ReceiptHandle: m.ReceiptHandle,
		})
		if derr != nil {
			w.Log.Error("delete failed", "id", aws.ToString(m.MessageId), "err", derr)
		}
		return
	}

	receives, _ := strconv.Atoi(m.Attributes[string(types.MessageSystemAttributeNameApproximateReceiveCount)])
	delay := Backoff(receives)
	w.Log.Warn("handler failed, retrying later",
		"id", aws.ToString(m.MessageId), "receives", receives, "retry_in", delay.String(), "err", err)
	_, _ = w.API.ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{
		QueueUrl:          aws.String(w.QueueURL),
		ReceiptHandle:     m.ReceiptHandle,
		VisibilityTimeout: int32(delay / time.Second),
	})
}

func (w *Worker) heartbeat(ctx context.Context, receipt *string) {
	t := time.NewTicker(w.Heartbeat)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, err := w.API.ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{
				QueueUrl:          aws.String(w.QueueURL),
				ReceiptHandle:     receipt,
				VisibilityTimeout: int32(w.Visibility / time.Second),
			})
			if err != nil && ctx.Err() == nil {
				w.Log.Warn("heartbeat failed", "err", err)
			}
		}
	}
}

// Backoff is 10s, 20s, 40s ... capped at 15 minutes, by receive count.
func Backoff(receives int) time.Duration {
	if receives < 1 {
		receives = 1
	}
	d := 10 * time.Second
	for i := 1; i < receives && d < 15*time.Minute; i++ {
		d *= 2
	}
	return min(d, 15*time.Minute)
}
