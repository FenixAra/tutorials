// Package linkcache is shorty's redirect lookup with cache-aside,
// singleflight and jittered TTLs.
package linkcache

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"golang.org/x/sync/singleflight"
)

// Cache is the same interface shorty uses (internal/cache).
type Cache interface {
	Get(ctx context.Context, code string) (url string, ok bool, err error)
	Set(ctx context.Context, code, url string, ttl time.Duration) error
	Delete(ctx context.Context, code string) error
}

// Store is the database side: Postgres in shorty.
type Store interface {
	GetURL(ctx context.Context, code string) (string, error)
}

var ErrNotFound = errors.New("link not found")

// notFound is cached for unknown codes so bots scanning random codes
// don't reach Postgres every time.
const notFound = "\x00notfound"

type Resolver struct {
	Cache       Cache
	Store       Store
	TTL         time.Duration // e.g. 24h
	Jitter      float64       // 0.1 means TTL +/- 10%
	NotFoundTTL time.Duration // e.g. 1m; 0 disables negative caching
	DBTimeout   time.Duration // limit for the shared database call
	Log         *slog.Logger

	group singleflight.Group
}

// jittered spreads expiry times so keys cached together don't expire together.
func (r *Resolver) jittered(ttl time.Duration) time.Duration {
	if r.Jitter <= 0 {
		return ttl
	}
	f := 1 + r.Jitter*(2*rand.Float64()-1) // between 1-j and 1+j
	return time.Duration(float64(ttl) * f)
}

// Resolve is cache-aside: try the cache, on a miss load from the store
// and fill the cache. Concurrent misses for one code share one load.
func (r *Resolver) Resolve(ctx context.Context, code string) (string, error) {
	u, ok, err := r.Cache.Get(ctx, code)
	if err != nil {
		r.Log.WarnContext(ctx, "cache get failed, using the database", "code", code, "err", err)
	}
	if ok {
		if u == notFound {
			return "", ErrNotFound
		}
		return u, nil
	}

	ch := r.group.DoChan(code, func() (any, error) {
		// Not the caller's ctx: if the first caller hangs up, the other
		// waiters still want the answer. Bound it with our own timeout.
		dbctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.DBTimeout)
		defer cancel()

		u, err := r.Store.GetURL(dbctx, code)
		if errors.Is(err, ErrNotFound) && r.NotFoundTTL > 0 {
			r.set(dbctx, code, notFound, r.NotFoundTTL)
			return "", err
		}
		if err != nil {
			return "", err
		}
		r.set(dbctx, code, u, r.jittered(r.TTL))
		return u, nil
	})

	select {
	case res := <-ch:
		if res.Err != nil {
			return "", res.Err
		}
		return res.Val.(string), nil
	case <-ctx.Done():
		return "", ctx.Err() // this caller gave up; the load carries on for the others
	}
}

func (r *Resolver) set(ctx context.Context, code, u string, ttl time.Duration) {
	if err := r.Cache.Set(ctx, code, u, ttl); err != nil {
		r.Log.WarnContext(ctx, "cache set failed", "code", code, "err", err)
	}
}

// Created is the write-through half: a new link goes into the cache right
// away, so the first click does not miss.
func (r *Resolver) Created(ctx context.Context, code, u string) {
	r.set(ctx, code, u, r.jittered(r.TTL))
}

// Deleted removes the entry after the database delete.
func (r *Resolver) Deleted(ctx context.Context, code string) error {
	r.group.Forget(code) // don't hand out a load that started before the delete
	return r.Cache.Delete(ctx, code)
}
