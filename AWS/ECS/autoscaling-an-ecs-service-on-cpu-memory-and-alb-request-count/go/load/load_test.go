package load

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// server counts new TCP connections and answers after a short delay,
// like a real API would.
func server(t *testing.T, delay time.Duration) (*httptest.Server, *atomic.Int64) {
	var conns atomic.Int64
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(http.StatusFound)
	}))
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, &conns
}

func TestRateAndConnections(t *testing.T) {
	def := func() *http.Client { return &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()} }
	tuned := func() *http.Client { return NewClient(200) }
	for _, tc := range []struct {
		name   string
		delay  time.Duration
		client func() *http.Client
	}{
		{"default transport 20ms", 20 * time.Millisecond, def},
		{"tuned transport 20ms", 20 * time.Millisecond, tuned},
		{"default transport 200ms", 200 * time.Millisecond, def},
		{"tuned transport 200ms", 200 * time.Millisecond, tuned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, conns := server(t, tc.delay)
			noRedirect := tc.client()
			noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
			res := Run(context.Background(), Config{URL: srv.URL + "/golang", RPS: 200, Duration: 2 * time.Second, Client: noRedirect})
			t.Logf("sent=%d status=%v p50=%v p99=%v new_conns=%d",
				res.Sent, res.Status, res.Percentile(50).Round(time.Millisecond), res.Percentile(99).Round(time.Millisecond), conns.Load())
			if res.Sent < 350 || res.Status[302] != res.Sent {
				t.Errorf("sent=%d status=%v", res.Sent, res.Status)
			}
		})
	}
}
