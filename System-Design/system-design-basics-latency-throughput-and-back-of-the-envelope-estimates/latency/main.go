// Command latency measures a few operations on this machine so the
// "latency numbers" table is ours and not copied from a slide.
//
//	DATABASE_URL=postgres://... REDIS_ADDR=127.0.0.1:6379 SHORTY_URL=http://localhost:8080/docs go run ./latency
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func measure(name string, n int, f func()) {
	d := make([]time.Duration, n)
	for i := range d {
		start := time.Now()
		f()
		d[i] = time.Since(start)
	}
	slices.Sort(d)
	fmt.Printf("%-40s p50 %10v   p99 %10v\n", name, d[n/2], d[n*99/100])
}

// tiny is for operations faster than the clock: time.Now() itself costs
// tens of nanoseconds, so we let testing.Benchmark run them in a loop.
func tiny(name string, f func()) {
	r := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			f()
		}
	})
	fmt.Printf("%-40s     %10v per op\n", name, time.Duration(r.NsPerOp()))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()

	m := map[string]string{}
	for i := range 100_000 {
		m[fmt.Sprint(i)] = "https://example.com"
	}
	tiny("map lookup (100k keys)", func() { _ = m["4242"] })

	buf := make([]byte, 1024)
	tiny("sha256 of 1 KB", func() { sha256.Sum256(buf) })

	link := map[string]any{"code": "docs", "url": "https://example.com/docs", "clicks": 42}
	tiny("json.Marshal small map", func() { json.Marshal(link) })

	f, err := os.CreateTemp("", "fsync")
	must(err)
	defer os.Remove(f.Name())
	page := make([]byte, 4096)
	measure("write 4 KB + fsync (local SSD)", 1_000, func() {
		f.Write(page)
		must(f.Sync())
	})

	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		rdb := redis.NewClient(&redis.Options{Addr: addr})
		must(rdb.Set(ctx, "shorty:link:docs", "https://example.com/docs", 0).Err())
		measure("redis GET (localhost, docker)", 5_000, func() { rdb.Get(ctx, "shorty:link:docs") })
	}

	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		conn, err := pgx.Connect(ctx, dsn)
		must(err)
		defer conn.Close(ctx)
		var url string
		measure("postgres SELECT by code (localhost)", 5_000, func() {
			must(conn.QueryRow(ctx, "SELECT url FROM links WHERE code = $1", "a87ff67").Scan(&url))
		})
	}

	if target := os.Getenv("SHORTY_URL"); target != "" {
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse // measure the 302, don't follow it
		}}
		measure("shorty redirect, full HTTP (localhost)", 5_000, func() {
			resp, err := client.Get(target)
			must(err)
			resp.Body.Close()
		})
	}
}
