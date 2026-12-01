package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fenixara/shorty/internal/db"
	"github.com/fenixara/shorty/internal/links"
)

// fakeLinks is a LinkService backed by a map.
type fakeLinks struct {
	m map[string]db.Link
}

func (f *fakeLinks) Create(_ context.Context, u, code string) (db.Link, error) {
	if !strings.HasPrefix(u, "http") {
		return db.Link{}, links.ErrInvalidURL
	}
	if code == "" {
		code = "abc1234"
	}
	if _, ok := f.m[code]; ok {
		return db.Link{}, links.ErrCodeTaken
	}
	l := db.Link{Code: code, URL: u, CreatedAt: time.Unix(0, 0).UTC()}
	f.m[code] = l
	return l, nil
}

func (f *fakeLinks) Resolve(_ context.Context, code string) (string, error) {
	if code == "boom" {
		panic("boom")
	}
	l, ok := f.m[code]
	if !ok {
		return "", links.ErrNotFound
	}
	return l.URL, nil
}

func (f *fakeLinks) Get(_ context.Context, code string) (db.Link, error) {
	l, ok := f.m[code]
	if !ok {
		return db.Link{}, links.ErrNotFound
	}
	return l, nil
}

func (f *fakeLinks) Delete(_ context.Context, code string) error {
	if _, ok := f.m[code]; !ok {
		return links.ErrNotFound
	}
	delete(f.m, code)
	return nil
}

type pingFunc func(context.Context) error

func (p pingFunc) Ping(ctx context.Context) error { return p(ctx) }

func newTestServer(checks []Check) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(&fakeLinks{m: map[string]db.Link{}}, "http://sho.rt", log, checks).Handler()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLinkLifecycle(t *testing.T) {
	h := newTestServer(nil)

	rec := do(t, h, "POST", "/links", `{"url":"https://go.dev/","code":"golang"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var got linkResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ShortURL != "http://sho.rt/golang" {
		t.Errorf("short_url = %q", got.ShortURL)
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Error("missing X-Request-Id header")
	}

	rec = do(t, h, "GET", "/golang", "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://go.dev/" {
		t.Errorf("redirect: %d Location=%q", rec.Code, rec.Header().Get("Location"))
	}

	rec = do(t, h, "GET", "/links/golang", "")
	if rec.Code != http.StatusOK {
		t.Errorf("get: %d", rec.Code)
	}

	rec = do(t, h, "DELETE", "/links/golang", "")
	if rec.Code != http.StatusNoContent {
		t.Errorf("delete: %d", rec.Code)
	}
	rec = do(t, h, "GET", "/golang", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("after delete: %d", rec.Code)
	}
}

func TestErrors(t *testing.T) {
	h := newTestServer(nil)
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"bad json", "POST", "/links", `{"url":`, http.StatusBadRequest},
		{"unknown field", "POST", "/links", `{"url":"https://go.dev","extra":1}`, http.StatusBadRequest},
		{"bad url", "POST", "/links", `{"url":"ftp://x"}`, http.StatusUnprocessableEntity},
		{"wrong method", "PUT", "/links", `{}`, http.StatusMethodNotAllowed},
		{"unknown code", "GET", "/nope123", "", http.StatusNotFound},
		{"panic", "GET", "/boom", "", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, tt.method, tt.path, tt.body)
			if rec.Code != tt.want {
				t.Errorf("got %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
		})
	}

	do(t, h, "POST", "/links", `{"url":"https://go.dev/","code":"taken"}`)
	if rec := do(t, h, "POST", "/links", `{"url":"https://go.dev/","code":"taken"}`); rec.Code != http.StatusConflict {
		t.Errorf("duplicate: got %d, want 409", rec.Code)
	}
}

func TestReadyz(t *testing.T) {
	ok := pingFunc(func(context.Context) error { return nil })
	down := pingFunc(func(context.Context) error { return errors.New("connection refused") })

	tests := []struct {
		name      string
		pg, redis Pinger
		want      int
	}{
		{"all up", ok, ok, http.StatusOK},
		{"redis down is still ready", ok, down, http.StatusOK},
		{"postgres down", down, ok, http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestServer([]Check{
				{Name: "postgres", Pinger: tt.pg, Required: true},
				{Name: "redis", Pinger: tt.redis},
			})
			rec := do(t, h, "GET", "/readyz", "")
			if rec.Code != tt.want {
				t.Errorf("got %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
		})
	}
}
