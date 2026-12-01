package resilience

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errDown = errors.New("503 service unavailable")

// TestRetryAmplification: the downstream is fully down and 1000 requests come in.
func TestRetryAmplification(t *testing.T) {
	run := func(name string, call func(context.Context, func(context.Context) error) error) {
		var calls atomic.Int64
		down := func(context.Context) error { calls.Add(1); return errDown }
		for range 1000 {
			call(context.Background(), down)
		}
		t.Logf("%-28s %5d calls to the broken service", name, calls.Load())
	}
	fast := Retry{Attempts: 4, Base: 50 * time.Microsecond, Max: time.Millisecond}

	run("no retries", func(ctx context.Context, f func(context.Context) error) error { return f(ctx) })
	run("4 attempts", fast.Do)

	withBudget := fast
	withBudget.Budget = &Budget{Ratio: 0.1, Window: 10 * time.Second}
	run("4 attempts + 10% budget", withBudget.Do)

	br := &Breaker{Threshold: 5, Cooldown: time.Minute}
	run("4 attempts + breaker", func(ctx context.Context, f func(context.Context) error) error {
		return fast.Do(ctx, func(ctx context.Context) error { return br.Do(ctx, f) })
	})
}

func TestBreakerStates(t *testing.T) {
	var changes []string
	br := &Breaker{Threshold: 3, Cooldown: 50 * time.Millisecond,
		OnChange: func(from, to string) { changes = append(changes, from+"->"+to) }}
	fail := func(context.Context) error { return errDown }
	ok := func(context.Context) error { return nil }
	ctx := context.Background()

	for range 3 {
		br.Do(ctx, fail)
	}
	if err := br.Do(ctx, ok); !errors.Is(err, ErrOpen) {
		t.Fatalf("want ErrOpen while open, got %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if err := br.Do(ctx, ok); err != nil {
		t.Fatalf("probe should pass, got %v", err)
	}
	t.Logf("state changes: %v", changes)
	want := []string{"closed->open", "open->half-open", "half-open->closed"}
	if len(changes) != 3 || changes[0] != want[0] || changes[1] != want[1] || changes[2] != want[2] {
		t.Fatalf("got %v, want %v", changes, want)
	}
}

func TestPermanentErrorsDontTripTheBreaker(t *testing.T) {
	br := &Breaker{Threshold: 2, Cooldown: time.Minute}
	for range 10 {
		br.Do(context.Background(), func(context.Context) error { return Permanent{errors.New("404")} })
	}
	if err := br.Do(context.Background(), func(context.Context) error { return nil }); err != nil {
		t.Fatalf("breaker opened on 404s: %v", err)
	}
}

// TestJitter: 100 clients fail at the same moment and retry once.
func TestJitter(t *testing.T) {
	buckets := func(r Retry, jitter bool) map[time.Duration]int {
		m := map[time.Duration]int{}
		for range 100 {
			d := r.Base << 2 // third retry without jitter: everyone sleeps exactly 400ms
			if jitter {
				d = r.backoff(2)
			}
			m[d.Truncate(100*time.Millisecond)]++
		}
		return m
	}
	r := Retry{Base: 100 * time.Millisecond, Max: 2 * time.Second}
	t.Logf("no jitter:   %v", buckets(r, false))
	t.Logf("full jitter: %v", buckets(r, true))
}

func TestCheckerTimeoutAndBulkhead(t *testing.T) {
	var hits atomic.Int64
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()

	c := &Checker{
		Endpoint:   slow.URL,
		HTTP:       &http.Client{Timeout: 5 * time.Second},
		PerAttempt: 100 * time.Millisecond,
		Retry:      Retry{Attempts: 3, Base: 20 * time.Millisecond, Max: 200 * time.Millisecond},
		Breaker:    &Breaker{Threshold: 1000, Cooldown: time.Second},
		Bulkhead:   NewBulkhead(10),
	}

	start := time.Now()
	err := c.Check(context.Background(), "https://example.com/a")
	took := time.Since(start)
	t.Logf("one check against a hanging scanner: %v after %v (%d attempts)", err, took.Round(10*time.Millisecond), hits.Load())
	if err == nil || took > time.Second {
		t.Fatalf("want a timeout error well under 1s, got %v after %v", err, took)
	}

	var full atomic.Int64
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if errors.Is(c.Check(context.Background(), "https://example.com/b"), ErrBulkheadFull) {
				full.Add(1)
			}
		})
	}
	wg.Wait()
	t.Logf("50 concurrent checks, bulkhead of 10: %d rejected straight away", full.Load())
	if full.Load() < 30 {
		t.Fatalf("bulkhead let too many through: only %d rejected", full.Load())
	}
}

func TestCheckerHappyAndPermanent(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Query().Get("url") == "https://bad.example.com" {
			w.WriteHeader(http.StatusUnprocessableEntity)
		}
	}))
	defer srv.Close()
	c := &Checker{Endpoint: srv.URL, HTTP: srv.Client(), PerAttempt: time.Second,
		Retry:   Retry{Attempts: 3, Base: time.Millisecond, Max: 10 * time.Millisecond},
		Breaker: &Breaker{Threshold: 5, Cooldown: time.Second}, Bulkhead: NewBulkhead(10)}

	if err := c.Check(context.Background(), "https://example.com"); err != nil {
		t.Fatal(err)
	}
	err := c.Check(context.Background(), "https://bad.example.com")
	var p Permanent
	if !errors.As(err, &p) || hits.Load() != 2 {
		t.Fatalf("want one try and a Permanent error, got %v after %d hits", err, hits.Load())
	}
}
