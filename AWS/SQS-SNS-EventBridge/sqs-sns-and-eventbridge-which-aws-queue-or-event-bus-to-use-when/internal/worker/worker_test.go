package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

type fakeSQS struct {
	mu         sync.Mutex
	batches    [][]types.Message
	deleted    []string
	visibility map[string][]int32
	cancel     context.CancelFunc
}

func (f *fakeSQS) ReceiveMessage(ctx context.Context, _ *sqs.ReceiveMessageInput, _ ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.batches) == 0 {
		f.cancel() // nothing left: stop the worker
		return &sqs.ReceiveMessageOutput{}, nil
	}
	b := f.batches[0]
	f.batches = f.batches[1:]
	return &sqs.ReceiveMessageOutput{Messages: b}, nil
}

func (f *fakeSQS) DeleteMessage(_ context.Context, in *sqs.DeleteMessageInput, _ ...func(*sqs.Options)) (*sqs.DeleteMessageOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, aws.ToString(in.ReceiptHandle))
	return &sqs.DeleteMessageOutput{}, nil
}

func (f *fakeSQS) ChangeMessageVisibility(_ context.Context, in *sqs.ChangeMessageVisibilityInput, _ ...func(*sqs.Options)) (*sqs.ChangeMessageVisibilityOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := aws.ToString(in.ReceiptHandle)
	f.visibility[r] = append(f.visibility[r], in.VisibilityTimeout)
	return &sqs.ChangeMessageVisibilityOutput{}, nil
}

func msg(id, body, receives string) types.Message {
	return types.Message{
		MessageId:     aws.String(id),
		ReceiptHandle: aws.String("rh-" + id),
		Body:          aws.String(body),
		Attributes:    map[string]string{"ApproximateReceiveCount": receives},
	}
}

func TestWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeSQS{
		batches: [][]types.Message{{
			msg("ok", "fast", "1"),
			msg("slow", "slow", "1"),
			msg("bad", "fail", "3"),
		}},
		visibility: map[string][]int32{},
		cancel:     cancel,
	}
	w := &Worker{
		API:        f,
		QueueURL:   "https://sqs.ap-south-1.amazonaws.com/111122223333/shorty-clicks",
		Log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Visibility: 60 * time.Second,
		Heartbeat:  20 * time.Millisecond,
		Handler: func(ctx context.Context, body string) error {
			switch body {
			case "slow":
				time.Sleep(70 * time.Millisecond)
			case "fail":
				return errors.New("downstream said no")
			}
			return nil
		},
	}

	if err := w.Run(ctx); err != nil {
		t.Fatal(err)
	}

	if len(f.deleted) != 2 {
		t.Fatalf("deleted %v, want rh-ok and rh-slow", f.deleted)
	}
	if hb := f.visibility["rh-slow"]; len(hb) < 2 || hb[0] != 60 {
		t.Errorf("slow message heartbeats = %v, want at least two of 60", hb)
	}
	if got := f.visibility["rh-bad"]; len(got) == 0 || got[len(got)-1] != 40 {
		t.Errorf("failed message visibility = %v, want back-off 40 on third receive", got)
	}
}

func TestBackoff(t *testing.T) {
	cases := map[int]time.Duration{0: 10 * time.Second, 1: 10 * time.Second, 2: 20 * time.Second, 3: 40 * time.Second, 10: 15 * time.Minute}
	for n, want := range cases {
		if got := Backoff(n); got != want {
			t.Errorf("Backoff(%d) = %v, want %v", n, got, want)
		}
	}
}
