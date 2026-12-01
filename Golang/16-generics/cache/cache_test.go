package cache

import (
	"sync"
	"testing"
	"time"
)

func TestExpiry(t *testing.T) {
	c := New[string, int](time.Minute)
	now := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }

	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("got %d %v, want 1 true", v, ok)
	}
	now = now.Add(2 * time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be expired")
	}
}

func TestConcurrent(t *testing.T) {
	c := New[int, string](time.Minute)
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			c.Set(i%10, "x")
			c.Get(i % 10)
		})
	}
	wg.Wait()
	if c.Len() != 10 {
		t.Fatalf("len = %d, want 10", c.Len())
	}
}
