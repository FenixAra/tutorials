package notify

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DATABASE_URL points at a server; the test creates and uses a "notify" database.
func setup(t *testing.T) *pgxpool.Pool {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	admin.Exec(ctx, "CREATE DATABASE notify") // ignore "already exists"
	admin.Close(ctx)

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = "notify"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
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
	db.Exec(ctx, "TRUNCATE user_channels, notifications")

	// 1,000 users. Everyone has email, every 2nd has push, every 10th
	// opted in to SMS. Every 50th phone number is a landline.
	for u := int64(1); u <= 1000; u++ {
		db.Exec(ctx, `INSERT INTO user_channels VALUES ($1, 'email', $2, true)`, u, fmt.Sprintf("user%d@example.com", u))
		if u%2 == 0 {
			db.Exec(ctx, `INSERT INTO user_channels VALUES ($1, 'push', $2, true)`, u, fmt.Sprintf("device-%d", u))
		}
		if u%10 == 0 {
			phone := fmt.Sprintf("+9198%08d", u)
			if u%50 == 0 {
				phone = "landline-" + phone
			}
			db.Exec(ctx, `INSERT INTO user_channels VALUES ($1, 'sms', $2, $3)`, u, phone, u%30 != 0)
		}
	}
	t.Cleanup(db.Close)
	return db
}

// fakeSender fails a share of sends with a transient error and rejects
// bad addresses permanently. It counts deliveries per notification id.
type fakeSender struct {
	failRate  float64
	mu        sync.Mutex
	delivered map[string]int
	calls     atomic.Int64
}

func (s *fakeSender) Send(ctx context.Context, n Notification) error {
	s.calls.Add(1)
	if strings.HasPrefix(n.Address, "landline-") {
		return fmt.Errorf("%w: number cannot receive SMS", ErrPermanent)
	}
	if rand.Float64() < s.failRate {
		return errors.New("provider returned 503")
	}
	s.mu.Lock()
	s.delivered[n.ID]++
	s.mu.Unlock()
	return nil
}

func drain(t *testing.T, db *pgxpool.Pool, workers []*Worker) {
	ctx := context.Background()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		var wg sync.WaitGroup
		for _, w := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					n, err := w.RunOnce(ctx, 50)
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
		var pending int
		db.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE status = 'pending'`).Scan(&pending)
		if pending == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond) // wait for retries to become due
	}
	t.Fatal("notifications still pending after 30s")
}

func report(t *testing.T, db *pgxpool.Pool) {
	rows, _ := db.Query(context.Background(), `
		SELECT channel, status, count(*), max(attempts)
		FROM notifications GROUP BY 1, 2 ORDER BY 1, 2`)
	for rows.Next() {
		var ch, st string
		var n, maxA int
		rows.Scan(&ch, &st, &n, &maxA)
		t.Logf("%-5s %-4s %4d  max attempts %d", ch, st, n, maxA)
	}
}

func TestFanOutRetryDeadLetter(t *testing.T) {
	db := setup(t)
	ctx := context.Background()

	users := make([]int64, 1000)
	for i := range users {
		users[i] = int64(i + 1)
	}
	ev := Event{
		EventID: "order-shipped-2026-11-19", Template: "order_shipped",
		UserIDs: users, Payload: map[string]any{"eta": "2 days"},
		Channels: []string{"email", "push", "sms"},
	}
	n1, err := FanOut(ctx, db, ev)
	if err != nil {
		t.Fatal(err)
	}
	n2, _ := FanOut(ctx, db, ev) // the same event published again
	t.Logf("fan-out: first=%d rows, repeat=%d rows", n1, n2)

	sender := &fakeSender{failRate: 0.2, delivered: map[string]int{}}
	var workers []*Worker
	for _, ch := range []string{"email", "email", "push", "sms"} {
		workers = append(workers, &Worker{DB: db, Channel: ch, Sender: sender,
			MaxAttempts: 5, BaseDelay: 5 * time.Millisecond, MaxDelay: 200 * time.Millisecond})
	}
	start := time.Now()
	drain(t, db, workers)
	t.Logf("drained in %s, %d send calls", time.Since(start).Round(time.Millisecond), sender.calls.Load())
	report(t, db)

	twice := 0
	for _, c := range sender.delivered {
		if c > 1 {
			twice++
		}
	}
	t.Logf("delivered=%d, delivered more than once=%d", len(sender.delivered), twice)
	if n2 != 0 || twice != 0 {
		t.Fatal("duplicates")
	}
}

func TestProviderDownThenReplay(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	FanOut(ctx, db, Event{EventID: "otp-1", Template: "otp", UserIDs: []int64{1, 2, 3},
		Payload: map[string]any{}, Channels: []string{"email"}})

	down := &fakeSender{failRate: 1, delivered: map[string]int{}}
	w := &Worker{DB: db, Channel: "email", Sender: down,
		MaxAttempts: 5, BaseDelay: 5 * time.Millisecond, MaxDelay: 200 * time.Millisecond}
	drain(t, db, []*Worker{w})
	report(t, db)

	// The provider is back. Replay the dead letters.
	tag, _ := db.Exec(ctx, `UPDATE notifications
		SET status = 'pending', attempts = 0, next_attempt_at = now()
		WHERE status = 'dead' AND last_error LIKE 'provider returned 5%'`)
	t.Logf("replayed %d", tag.RowsAffected())
	w.Sender = &fakeSender{delivered: map[string]int{}}
	drain(t, db, []*Worker{w})
	report(t, db)
}
