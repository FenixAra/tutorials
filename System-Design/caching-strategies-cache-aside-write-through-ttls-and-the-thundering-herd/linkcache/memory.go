package linkcache

import (
	"context"
	"sync"
	"time"
)

// Memory is an in-process Cache for tests and the demo.
type Memory struct {
	mu  sync.Mutex
	m   map[string]entry
	now func() time.Time
}

type entry struct {
	url     string
	expires time.Time
}

func NewMemory() *Memory { return &Memory{m: map[string]entry{}, now: time.Now} }

func (c *Memory) Get(_ context.Context, code string) (string, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[code]
	if !ok || c.now().After(e.expires) {
		return "", false, nil
	}
	return e.url, true, nil
}

func (c *Memory) Set(_ context.Context, code, url string, ttl time.Duration) error {
	c.mu.Lock()
	c.m[code] = entry{url, c.now().Add(ttl)}
	c.mu.Unlock()
	return nil
}

func (c *Memory) Delete(_ context.Context, code string) error {
	c.mu.Lock()
	delete(c.m, code)
	c.mu.Unlock()
	return nil
}
