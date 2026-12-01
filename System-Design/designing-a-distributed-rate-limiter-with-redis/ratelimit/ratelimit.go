// Package ratelimit is a token bucket rate limiter shared by every app
// instance through Redis. The whole read-refill-take step runs in one Lua
// script, so two instances can never spend the same token.
package ratelimit

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

//go:embed token_bucket.lua
var tokenBucketLua string

var tokenBucket = redis.NewScript(tokenBucketLua)

// Result is what one call to Allow decided.
type Result struct {
	Allowed    bool
	Remaining  int64
	RetryAfter time.Duration
	Degraded   bool // true when Redis failed and the local fallback decided
}

type Limiter struct {
	rdb      redis.Scripter
	capacity int64
	perSec   float64
	Timeout  time.Duration // per call budget for Redis, default 50ms

	// After a Redis failure, skip Redis until this time (unix nanos), so
	// every request doesn't pay the full timeout while Redis is down.
	downUntil atomic.Int64

	mu    sync.Mutex
	local map[string]*rate.Limiter // fallback used only when Redis is down
	share float64                  // this instance's share of the global rate
}

// New returns a limiter allowing bursts of capacity and perSec tokens per
// second after that. instances is how many app instances run; it is only
// used to size the local fallback when Redis is unreachable.
func New(rdb redis.Scripter, capacity int64, perSec float64, instances int) *Limiter {
	if instances < 1 {
		instances = 1
	}
	return &Limiter{
		rdb:      rdb,
		capacity: capacity,
		perSec:   perSec,
		Timeout:  50 * time.Millisecond,
		local:    map[string]*rate.Limiter{},
		share:    1 / float64(instances),
	}
}

// Warm loads the script into Redis so the first requests don't pay for
// the EVALSHA, NOSCRIPT, EVAL round trip.
func (l *Limiter) Warm(ctx context.Context) error {
	return tokenBucket.Load(ctx, l.rdb).Err()
}

// Allow spends one token for key.
func (l *Limiter) Allow(ctx context.Context, key string) (Result, error) {
	if time.Now().UnixNano() < l.downUntil.Load() {
		return l.allowLocal(key), nil
	}
	ctx, cancel := context.WithTimeout(ctx, l.Timeout)
	defer cancel()

	res, err := tokenBucket.Run(ctx, l.rdb, []string{"rl:{" + key + "}"},
		l.capacity, l.perSec, 1).Int64Slice()
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return Result{}, err
		}
		// Redis is slow or down. Don't take the API down with it and don't
		// remove all limits either: fall back to a per-instance bucket.
		slog.Warn("rate limiter: redis failed, using local fallback", "err", err)
		l.downUntil.Store(time.Now().Add(time.Second).UnixNano())
		return l.allowLocal(key), nil
	}
	if len(res) != 3 {
		return Result{}, fmt.Errorf("unexpected script reply %v", res)
	}
	return Result{
		Allowed:    res[0] == 1,
		Remaining:  res[1],
		RetryAfter: time.Duration(res[2]) * time.Millisecond,
	}, nil
}

func (l *Limiter) allowLocal(key string) Result {
	l.mu.Lock()
	lim, ok := l.local[key]
	if !ok {
		burst := max(1, int(float64(l.capacity)*l.share))
		lim = rate.NewLimiter(rate.Limit(l.perSec*l.share), burst)
		l.local[key] = lim
	}
	l.mu.Unlock()
	return Result{Allowed: lim.Allow(), Degraded: true}
}
