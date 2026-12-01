package resilience

import (
	"context"
	"errors"
)

var ErrBulkheadFull = errors.New("bulkhead full")

// Bulkhead caps how many calls to one dependency run at once, so a slow
// dependency can't take every goroutine and connection in the service.
type Bulkhead struct{ slots chan struct{} }

func NewBulkhead(n int) *Bulkhead { return &Bulkhead{slots: make(chan struct{}, n)} }

func (b *Bulkhead) Do(ctx context.Context, fn func(context.Context) error) error {
	select {
	case b.slots <- struct{}{}:
	default:
		return ErrBulkheadFull // reject now instead of queueing behind a slow call
	}
	defer func() { <-b.slots }()
	return fn(ctx)
}
