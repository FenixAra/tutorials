// Package clicks counts visits per short code.
package clicks

import "sync"

// Counter is safe for use from many goroutines.
type Counter struct {
	mu sync.Mutex
	m  map[string]int
}

// New returns an empty Counter.
func New() *Counter { return &Counter{m: map[string]int{}} }

// Hit records one visit and returns the new total for code.
func (c *Counter) Hit(code string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[code]++
	return c.m[code]
}
