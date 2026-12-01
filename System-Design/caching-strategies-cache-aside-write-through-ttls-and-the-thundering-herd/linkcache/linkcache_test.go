package linkcache

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// slowStore pretends to be Postgres under load: every query takes 50ms.
type slowStore struct {
	calls atomic.Int64
	urls  map[string]string
}

func (s *slowStore) GetURL(ctx context.Context, code string) (string, error) {
	s.calls.Add(1)
	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	u, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}
	return u, nil
}

func newResolver(c Cache, s Store) *Resolver {
	return &Resolver{
		Cache: c, Store: s,
		TTL: 24 * time.Hour, Jitter: 0.1, NotFoundTTL: time.Minute, DBTimeout: time.Second,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// hammer sends n concurrent requests for one cold code.
func hammer(t *testing.T, resolve func(context.Context, string) (string, error), n int) {
	t.Helper()
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if _, err := resolve(context.Background(), "docs"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

// naive is plain cache-aside with no stampede protection.
func naive(c Cache, s Store) func(context.Context, string) (string, error) {
	return func(ctx context.Context, code string) (string, error) {
		if u, ok, _ := c.Get(ctx, code); ok {
			return u, nil
		}
		u, err := s.GetURL(ctx, code)
		if err == nil {
			c.Set(ctx, code, u, time.Hour)
		}
		return u, err
	}
}

func TestStampede(t *testing.T) {
	urls := map[string]string{"docs": "https://example.com/docs"}

	s1 := &slowStore{urls: urls}
	hammer(t, naive(NewMemory(), s1), 1000)

	s2 := &slowStore{urls: urls}
	r := newResolver(NewMemory(), s2)
	hammer(t, r.Resolve, 1000)

	t.Logf("1000 concurrent misses: naive=%d database calls, singleflight=%d", s1.calls.Load(), s2.calls.Load())
	if s2.calls.Load() != 1 {
		t.Fatalf("want 1 database call, got %d", s2.calls.Load())
	}
}

func TestNotFoundIsCached(t *testing.T) {
	s := &slowStore{urls: map[string]string{}}
	r := newResolver(NewMemory(), s)
	for range 5 {
		if _, err := r.Resolve(context.Background(), "nope123"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	}
	if s.calls.Load() != 1 {
		t.Fatalf("want 1 database call for 5 lookups of a missing code, got %d", s.calls.Load())
	}
}

func TestCallerCancelDoesNotFailOthers(t *testing.T) {
	s := &slowStore{urls: map[string]string{"docs": "https://example.com/docs"}}
	r := newResolver(NewMemory(), s)

	impatient, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	errs := make(chan error, 2)
	go func() { _, err := r.Resolve(impatient, "docs"); errs <- err }()
	time.Sleep(time.Millisecond) // let the impatient caller start the load
	go func() { _, err := r.Resolve(context.Background(), "docs"); errs <- err }()

	e1, e2 := <-errs, <-errs
	if (e1 == nil) == (e2 == nil) {
		t.Fatalf("want exactly one error (the impatient caller), got %v and %v", e1, e2)
	}
}

func TestJitterSpreadsExpiry(t *testing.T) {
	r := newResolver(NewMemory(), nil)
	buckets := map[int]int{}
	for range 10_000 {
		h := int(r.jittered(24*time.Hour) / time.Hour)
		buckets[h]++
	}
	t.Logf("10k keys cached at once with 24h +/- 10%%, expiring per hour: %v", buckets)
	if len(buckets) < 5 {
		t.Fatalf("expiry not spread: %v", buckets)
	}
}

// Runs only when REDIS_ADDR is set, e.g. REDIS_ADDR=127.0.0.1:6379.
func TestRedisStampede(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set")
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	ctx := context.Background()
	rdb.Del(ctx, keyPrefix+"docs")

	s := &slowStore{urls: map[string]string{"docs": "https://example.com/docs"}}
	r := newResolver(Redis{rdb}, s)
	hammer(t, r.Resolve, 500)
	ttl := rdb.TTL(ctx, keyPrefix+"docs").Val()
	t.Logf("redis: database calls=%d, key TTL=%v", s.calls.Load(), ttl.Round(time.Minute))
	if s.calls.Load() != 1 {
		t.Fatalf("want 1 database call, got %d", s.calls.Load())
	}
}
