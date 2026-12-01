package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker is open")

type state int

const (
	closed state = iota
	open
	halfOpen
)

func (s state) String() string { return [...]string{"closed", "open", "half-open"}[s] }

// Breaker opens after Threshold failures in a row, fails fast while open,
// and after Cooldown lets one probe call through (half-open).
type Breaker struct {
	Threshold int
	Cooldown  time.Duration
	OnChange  func(from, to string) // optional, for logs and metrics

	mu       sync.Mutex
	state    state
	failures int
	openedAt time.Time
	probing  bool
}

func (b *Breaker) Do(ctx context.Context, fn func(context.Context) error) error {
	if err := b.before(); err != nil {
		return err
	}
	err := fn(ctx)
	b.after(err)
	return err
}

func (b *Breaker) before() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case open:
		if time.Since(b.openedAt) < b.Cooldown {
			return ErrOpen
		}
		b.set(halfOpen)
		fallthrough
	case halfOpen:
		if b.probing {
			return ErrOpen // one probe at a time
		}
		b.probing = true
	}
	return nil
}

func (b *Breaker) after(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var p Permanent
	failed := err != nil && !errors.As(err, &p) // a 404 is not the downstream being sick
	if b.state == halfOpen {
		b.probing = false
		if failed {
			b.openedAt = time.Now()
			b.set(open)
		} else {
			b.failures = 0
			b.set(closed)
		}
		return
	}
	if !failed {
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.Threshold {
		b.openedAt = time.Now()
		b.set(open)
	}
}

func (b *Breaker) set(s state) {
	if b.state != s && b.OnChange != nil {
		b.OnChange(b.state.String(), s.String())
	}
	b.state = s
}
