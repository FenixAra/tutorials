// Package resilience has the small pieces shorty uses when it calls
// another service: retries with jitter, a retry budget, a circuit
// breaker and a bulkhead.
package resilience

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Permanent marks an error that must not be retried (a 400, a 404).
type Permanent struct{ Err error }

func (p Permanent) Error() string { return p.Err.Error() }
func (p Permanent) Unwrap() error { return p.Err }

type Retry struct {
	Attempts int           // total tries, including the first
	Base     time.Duration // first backoff, e.g. 100ms
	Max      time.Duration // cap per sleep, e.g. 2s
	Budget   *Budget       // nil means no budget
}

// backoff is "full jitter": a random sleep between 0 and base*2^n, capped.
func (r Retry) backoff(n int) time.Duration {
	d := r.Base << n
	if d <= 0 || d > r.Max {
		d = r.Max
	}
	return rand.N(d + 1)
}

func (r Retry) Do(ctx context.Context, fn func(context.Context) error) error {
	if r.Budget != nil {
		r.Budget.request()
	}
	var err error
	for n := range r.Attempts {
		if err = fn(ctx); err == nil {
			return nil
		}
		if !retryable(err) || n == r.Attempts-1 {
			return err
		}
		if r.Budget != nil && !r.Budget.allowRetry() {
			return err // the downstream is struggling; don't pile on
		}
		t := time.NewTimer(r.backoff(n))
		select {
		case <-ctx.Done():
			t.Stop()
			return errors.Join(err, ctx.Err())
		case <-t.C:
		}
	}
	return err
}

// Budget allows retries only while they stay under Ratio of requests
// (for example 0.1 = at most one retry per ten requests). Counts decay
// every Window so an old burst doesn't block retries forever.
type Budget struct {
	Ratio  float64
	Window time.Duration

	mu       sync.Mutex
	start    time.Time
	requests float64
	retries  float64
}

func (b *Budget) roll() {
	now := time.Now()
	if now.Sub(b.start) > b.Window {
		b.start, b.requests, b.retries = now, b.requests/2, b.retries/2
	}
}

func (b *Budget) request() {
	b.mu.Lock()
	b.roll()
	b.requests++
	b.mu.Unlock()
}

func (b *Budget) allowRetry() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.roll()
	if b.retries+1 > b.requests*b.Ratio {
		return false
	}
	b.retries++
	return true
}

// retryable says no to errors where another try can't help or would hurt.
func retryable(err error) bool {
	var p Permanent
	return !errors.As(err, &p) && !errors.Is(err, ErrOpen) && !errors.Is(err, ErrBulkheadFull)
}
