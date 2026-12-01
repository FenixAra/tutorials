package ratelimit

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func redisAddr(t *testing.T) string {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set")
	}
	return addr
}

// Three "app instances" (three separate clients) hammer the same key.
func TestSharedBucketAcrossInstances(t *testing.T) {
	addr := redisAddr(t)
	key := fmt.Sprintf("test-%d", time.Now().UnixNano())

	var limiters []*Limiter
	for range 3 {
		rdb := redis.NewClient(&redis.Options{Addr: addr, MinIdleConns: 20})
		defer rdb.Close()
		lim := New(rdb, 100, 10, 3)
		lim.Timeout = time.Second // a laptop burst through Docker port forwarding is slow
		if err := lim.Warm(context.Background()); err != nil {
			t.Fatal(err)
		}
		limiters = append(limiters, lim)
	}

	var allowed, denied atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for i := range 300 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := limiters[i%3].Allow(context.Background(), key)
			if err != nil {
				t.Error(err)
				return
			}
			if res.Degraded {
				t.Error("unexpected fallback")
			}
			if res.Allowed {
				allowed.Add(1)
			} else {
				denied.Add(1)
			}
		}()
	}
	wg.Wait()
	took := time.Since(start)
	t.Logf("allowed=%d denied=%d took=%s", allowed.Load(), denied.Load(), took)

	// 100 burst plus at most 10/s refill during the run.
	maxAllowed := 100 + int64(took.Seconds()*10) + 1
	if allowed.Load() < 100 || allowed.Load() > maxAllowed {
		t.Fatalf("allowed %d, want between 100 and %d", allowed.Load(), maxAllowed)
	}
}

// The naive version: read the counter in Go, then write it back.
func TestNaiveGetSetOverAdmits(t *testing.T) {
	addr := redisAddr(t)
	key := fmt.Sprintf("naive-%d", time.Now().UnixNano())
	rdb := redis.NewClient(&redis.Options{Addr: addr, PoolSize: 50})
	defer rdb.Close()
	ctx := context.Background()
	limit := 100

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for range 300 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := rdb.Get(ctx, key).Int()
			if err != nil && err != redis.Nil {
				t.Error(err)
				return
			}
			if n < limit {
				rdb.Set(ctx, key, n+1, time.Minute)
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	t.Logf("naive limiter allowed %d of 300 with limit %d", allowed.Load(), limit)
}

func TestRetryAfter(t *testing.T) {
	addr := redisAddr(t)
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	lim := New(rdb, 2, 0.5, 1) // 2 burst, one token every 2 seconds
	key := fmt.Sprintf("retry-%d", time.Now().UnixNano())
	ctx := context.Background()
	for i := range 3 {
		res, err := lim.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("call %d: allowed=%v remaining=%d retry_after=%s", i+1, res.Allowed, res.Remaining, res.RetryAfter)
	}
}

// Redis is down: the limiter falls back to a local bucket sized for one
// of three instances instead of failing every request.
func TestFallbackWhenRedisDown(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	defer rdb.Close()
	lim := New(rdb, 30, 3, 3)
	allowed := 0
	start := time.Now()
	for range 50 {
		res, err := lim.Allow(context.Background(), "down")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Degraded {
			t.Fatal("expected degraded result")
		}
		if res.Allowed {
			allowed++
		}
	}
	t.Logf("fallback allowed %d of 50 in %s", allowed, time.Since(start))
	if allowed != 10 {
		t.Fatalf("allowed %d, want 10 (a third of the burst)", allowed)
	}
}
