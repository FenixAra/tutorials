package smoke

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

func loadEvent(t *testing.T, name string) Event {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var ev Event
	if err := json.Unmarshal(b, &ev); err != nil {
		t.Fatal(err)
	}
	return ev
}

// fakeShorty answers like shorty, but only for requests that carry the test
// header, the way the ALB test listener rule only sends those to green.
func fakeShorty(t *testing.T, createStatus int) (*httptest.Server, *atomic.Int32) {
	var calls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(createStatus)
		w.Write([]byte(`{"code":"Ab3dE7x","url":"https://example.com/smoke"}`))
	})
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/smoke", http.StatusFound)
	})
	mux.HandleFunc("DELETE /links/{code}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-Shorty-Test") != "green" {
			http.Error(w, "this is blue", http.StatusTeapot)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func newHook(url string) *Hook {
	return &Hook{
		BaseURL:    url,
		TestHeader: map[string]string{"X-Shorty-Test": "green"},
		HTTP: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		MaxTries: 5,
	}
}

func TestHealthyGreen(t *testing.T) {
	srv, calls := fakeShorty(t, http.StatusCreated)
	res, err := newHook(srv.URL).Handle(context.Background(), loadEvent(t, "post-test-traffic-shift"))
	if err != nil || res.HookStatus != "SUCCEEDED" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if calls.Load() != 4 { // readyz, create, redirect, delete
		t.Errorf("calls = %d", calls.Load())
	}
}

func TestBrokenGreenRetriesThenFails(t *testing.T) {
	srv, _ := fakeShorty(t, http.StatusInternalServerError)
	h := newHook(srv.URL)

	res, _ := h.Handle(context.Background(), loadEvent(t, "post-test-traffic-shift"))
	if res.HookStatus != "IN_PROGRESS" || res.HookDetails["try"] != 1 || res.CallBackDelay != 20 {
		t.Fatalf("first call: %+v", res)
	}
	// ECS passes hookDetails back; on the 5th try we give up.
	res, _ = h.Handle(context.Background(), loadEvent(t, "post-test-traffic-shift-retry"))
	if res.HookStatus != "FAILED" {
		t.Fatalf("last call: %+v", res)
	}
}

func TestWithoutHeaderHitsBlue(t *testing.T) {
	srv, _ := fakeShorty(t, http.StatusCreated)
	h := newHook(srv.URL)
	h.TestHeader = nil
	if err := h.run(context.Background()); err == nil {
		t.Fatal("expected the smoke test to fail without the test header")
	}
}

func TestRollingBack(t *testing.T) {
	cases := map[string]bool{
		"post-test-traffic-shift":           false,
		"pre-production-traffic-shift":      false,
		"production-traffic-shift":          false,
		"production-traffic-shift-rollback": true,
	}
	for name, want := range cases {
		if got := loadEvent(t, name).RollingBack(); got != want {
			t.Errorf("%s: RollingBack() = %v, want %v", name, got, want)
		}
	}
}

func TestRollbackIsNeverBlocked(t *testing.T) {
	srv, calls := fakeShorty(t, http.StatusInternalServerError)
	res, _ := newHook(srv.URL).Handle(context.Background(), loadEvent(t, "production-traffic-shift-rollback"))
	if res.HookStatus != "SUCCEEDED" || calls.Load() != 0 {
		t.Fatalf("res=%+v calls=%d", res, calls.Load())
	}
}
