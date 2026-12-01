// Command ctxtimeout gives a slow call a deadline with context.
package main

import (
	"context"
	"fmt"
	"time"
)

// lookup pretends to call a slow service. ctx comes first, by convention.
func lookup(ctx context.Context, id int, cost time.Duration) (string, error) {
	select {
	case <-time.After(cost):
		return fmt.Sprintf("user-%d", id), nil
	case <-ctx.Done():
		return "", fmt.Errorf("lookup %d: %w", id, ctx.Err())
	}
}

func main() {
	for _, cost := range []time.Duration{50 * time.Millisecond, 300 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		start := time.Now()
		name, err := lookup(ctx, 7, cost)
		cancel()
		took := time.Since(start).Round(50 * time.Millisecond)
		fmt.Printf("cost %v: name=%q err=%v (took ~%v)\n", cost, name, err, took)
	}
}
