package links

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/fenixara/shorty/internal/shortcode"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestCreate(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newMemStore(), newMemCache(), time.Hour, nil, quiet)

	l, err := svc.Create(ctx, "https://go.dev/doc/", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Code) != shortcode.DefaultLength {
		t.Errorf("random code %q has length %d", l.Code, len(l.Code))
	}

	if _, err := svc.Create(ctx, "https://go.dev/", "golang"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, "https://example.com/", "golang"); !errors.Is(err, ErrCodeTaken) {
		t.Errorf("duplicate custom code: got %v, want ErrCodeTaken", err)
	}

	for _, bad := range []string{"", "ftp://example.com", "/relative", "https://", "javascript:alert(1)"} {
		if _, err := svc.Create(ctx, bad, ""); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("Create(%q): got %v, want ErrInvalidURL", bad, err)
		}
	}
}

func TestResolveUsesCache(t *testing.T) {
	ctx := context.Background()
	store, c := newMemStore(), newMemCache()
	sink := &memSink{}
	clicks := NewClickCounter(sink, quiet)
	svc := NewService(store, c, time.Hour, clicks, quiet)

	if _, err := svc.Create(ctx, "https://go.dev/", "golang"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		u, err := svc.Resolve(ctx, "golang")
		if err != nil || u != "https://go.dev/" {
			t.Fatalf("Resolve = %q, %v", u, err)
		}
	}
	if store.gets != 1 {
		t.Errorf("postgres was hit %d times, want 1 (then cache)", store.gets)
	}
	if err := clicks.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if sink.totals["golang"] != 3 {
		t.Errorf("clicks = %d, want 3", sink.totals["golang"])
	}

	if _, err := svc.Resolve(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown code: got %v, want ErrNotFound", err)
	}
}

func TestResolveWhenRedisIsDown(t *testing.T) {
	ctx := context.Background()
	store, c := newMemStore(), newMemCache()
	svc := NewService(store, c, time.Hour, nil, quiet)
	if _, err := svc.Create(ctx, "https://go.dev/", "golang"); err != nil {
		t.Fatal(err)
	}
	c.failGet = true
	u, err := svc.Resolve(ctx, "golang")
	if err != nil || u != "https://go.dev/" {
		t.Fatalf("Resolve with Redis down = %q, %v; want fallback to postgres", u, err)
	}
}

func TestDeleteClearsCache(t *testing.T) {
	ctx := context.Background()
	store, c := newMemStore(), newMemCache()
	svc := NewService(store, c, time.Hour, nil, quiet)
	if _, err := svc.Create(ctx, "https://go.dev/", "golang"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Resolve(ctx, "golang"); err != nil { // warms the cache
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, "golang"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Resolve(ctx, "golang"); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete: got %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctx, "golang"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: got %v, want ErrNotFound", err)
	}
}

func TestFlushKeepsCountsOnError(t *testing.T) {
	ctx := context.Background()
	sink := &memSink{fail: true}
	c := NewClickCounter(sink, quiet)
	c.Inc("a")
	c.Inc("a")
	if err := c.Flush(ctx); err == nil {
		t.Fatal("want error from first flush")
	}
	c.Inc("a")
	if err := c.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if sink.totals["a"] != 3 {
		t.Errorf("clicks = %d, want 3 (2 retried + 1 new)", sink.totals["a"])
	}
}
