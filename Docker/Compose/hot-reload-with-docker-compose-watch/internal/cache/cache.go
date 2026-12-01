// Package cache keeps hot links in Redis so redirects skip Postgres.
package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache maps a short code to its long URL.
type Cache interface {
	Get(ctx context.Context, code string) (url string, ok bool, err error)
	Set(ctx context.Context, code, url string, ttl time.Duration) error
	Delete(ctx context.Context, code string) error
	Ping(ctx context.Context) error
}

const keyPrefix = "shorty:link:"

// Redis is a Cache backed by Redis.
type Redis struct {
	rdb *redis.Client
}

// NewRedis parses a URL such as redis://redis:6379/0.
func NewRedis(url string) (*Redis, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	// Redirects must stay fast even when Redis is slow; fail fast and fall back to Postgres.
	opt.DialTimeout = 2 * time.Second
	opt.ReadTimeout = 500 * time.Millisecond
	opt.WriteTimeout = 500 * time.Millisecond
	return &Redis{rdb: redis.NewClient(opt)}, nil
}

func (r *Redis) Get(ctx context.Context, code string) (string, bool, error) {
	url, err := r.rdb.Get(ctx, keyPrefix+code).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return url, true, nil
}

func (r *Redis) Set(ctx context.Context, code, url string, ttl time.Duration) error {
	return r.rdb.Set(ctx, keyPrefix+code, url, ttl).Err()
}

func (r *Redis) Delete(ctx context.Context, code string) error {
	return r.rdb.Del(ctx, keyPrefix+code).Err()
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.rdb.Ping(ctx).Err()
}

func (r *Redis) Close() error { return r.rdb.Close() }

// Nop is used when REDIS_URL is empty: every lookup is a miss.
type Nop struct{}

func (Nop) Get(context.Context, string) (string, bool, error)        { return "", false, nil }
func (Nop) Set(context.Context, string, string, time.Duration) error { return nil }
func (Nop) Delete(context.Context, string) error                     { return nil }
func (Nop) Ping(context.Context) error                               { return nil }
