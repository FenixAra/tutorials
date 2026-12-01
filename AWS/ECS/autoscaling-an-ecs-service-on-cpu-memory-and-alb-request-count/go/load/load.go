// Package load sends HTTP requests at a fixed rate, the way real users do:
// the next request goes out on schedule even if earlier ones are slow.
package load

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"
)

type Config struct {
	URL      string
	RPS      int
	Duration time.Duration
	Client   *http.Client // nil = NewClient(RPS)
}

type Result struct {
	Sent      int
	Status    map[int]int // 0 = transport error
	Latencies []time.Duration
}

// Percentile returns the p-th percentile latency (0-100).
func (r Result) Percentile(p float64) time.Duration {
	if len(r.Latencies) == 0 {
		return 0
	}
	l := slices.Clone(r.Latencies)
	slices.Sort(l)
	i := int(float64(len(l)-1) * p / 100)
	return l[i]
}

// NewClient raises the idle connection limits (the default keeps 2 per host).
// In load_test.go this made no measurable difference at 200 req/s, but it
// costs nothing and avoids reconnect storms after a burst.
func NewClient(rps int) *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = rps
	t.MaxIdleConnsPerHost = rps
	return &http.Client{Transport: t, Timeout: 10 * time.Second}
}

func Run(ctx context.Context, cfg Config) Result {
	c := cfg.Client
	if c == nil {
		c = NewClient(cfg.RPS)
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Duration)
	defer cancel()

	res := Result{Status: map[int]int{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	tick := time.NewTicker(time.Second / time.Duration(cfg.RPS))
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			return res
		case <-tick.C:
		}
		res.Sent++
		wg.Go(func() {
			start := time.Now()
			code := 0
			req, _ := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodGet, cfg.URL, nil)
			resp, err := c.Do(req)
			if err == nil {
				code = resp.StatusCode
				resp.Body.Close()
			}
			mu.Lock()
			res.Status[code]++
			res.Latencies = append(res.Latencies, time.Since(start))
			mu.Unlock()
		})
	}
}
