package outbox

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setup(t *testing.T) *pgxpool.Pool {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile("../schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(schema)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE orders, outbox, processed_messages, loyalty_points`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

// memQueue is a stand-in for SQS that records every message it accepts.
type memQueue struct {
	mu       sync.Mutex
	messages []Event
	failNext bool
}

func (q *memQueue) Publish(ctx context.Context, events []Event) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.failNext {
		q.failNext = false
		return errors.New("queue unavailable")
	}
	q.messages = append(q.messages, events...)
	return nil
}

// A failing order leaves no event behind.
func TestRollbackTakesEventWithIt(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := Add(ctx, tx, "42", "order.placed", map[string]int{"order_id": 42}); err != nil {
			return err
		}
		return errors.New("payment declined")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM outbox`).Scan(&n)
	t.Logf("outbox rows after rollback: %d", n)
	if n != 0 {
		t.Fatal("event survived a rollback")
	}
}

// Three relays drain 1,000 events with no duplicates.
func TestThreeRelaysNoDuplicates(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	for i := range 1000 {
		if _, err := PlaceOrder(ctx, db, int64(i%50), 250000); err != nil {
			t.Fatal(err)
		}
	}
	q := &memQueue{}
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				n, err := RelayOnce(ctx, db, q, 50)
				if err != nil {
					t.Error(err)
					return
				}
				if n == 0 {
					return
				}
			}
		}()
	}
	wg.Wait()

	seen := map[string]int{}
	for _, m := range q.messages {
		seen[m.ID]++
	}
	dups := 0
	for _, c := range seen {
		if c > 1 {
			dups++
		}
	}
	var left int
	db.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE published_at IS NULL`).Scan(&left)
	t.Logf("published=%d unique=%d duplicates=%d unpublished_left=%d", len(q.messages), len(seen), dups, left)
	if len(seen) != 1000 || dups != 0 || left != 0 {
		t.Fatal("relay lost or duplicated events")
	}
}

// The queue is down for one batch: nothing is lost, it goes out next time.
func TestQueueDownThenUp(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	for i := range 5 {
		PlaceOrder(ctx, db, int64(i), 100000)
	}
	q := &memQueue{failNext: true}
	_, err := RelayOnce(ctx, db, q, 100)
	t.Logf("first relay: %v", err)
	n, err := RelayOnce(ctx, db, q, 100)
	t.Logf("second relay: published %d, err=%v", n, err)
	if n != 5 || len(q.messages) != 5 {
		t.Fatalf("got %d messages", len(q.messages))
	}
}

// crashAfterPublish accepts the batch and then "crashes" the relay before
// it can mark the rows as published.
type crashAfterPublish struct{ q *memQueue }

func (c crashAfterPublish) Publish(ctx context.Context, events []Event) error {
	c.q.Publish(ctx, events)
	return errors.New("relay killed after publish")
}

func TestCrashGivesDuplicatesConsumerDedupes(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	if _, err := PlaceOrder(ctx, db, 7, 1250000); err != nil { // 12,500 rupees
		t.Fatal(err)
	}
	q := &memQueue{}
	RelayOnce(ctx, db, crashAfterPublish{q}, 100) // sent, not marked
	RelayOnce(ctx, db, q, 100)                    // sent again, marked
	t.Logf("messages on the queue: %d", len(q.messages))

	for _, m := range q.messages {
		applied, err := HandleOrderPlaced(ctx, db, m)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("deliver %s applied=%v", m.ID, applied)
	}
	var points int64
	db.QueryRow(ctx, `SELECT points FROM loyalty_points WHERE customer_id = 7`).Scan(&points)
	t.Logf("customer 7 points: %d", points)
	if points != 125 {
		t.Fatalf("points = %d, want 125", points)
	}
}
