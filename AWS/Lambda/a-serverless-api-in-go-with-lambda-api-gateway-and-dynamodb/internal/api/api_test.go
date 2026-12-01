package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/fenixara/shorty-lambda/internal/store"
)

type memLinks struct {
	mu sync.Mutex
	m  map[string]store.Link
}

func (f *memLinks) Create(_ context.Context, code, url string, now time.Time) (store.Link, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.m[code]; ok {
		return store.Link{}, store.ErrCodeTaken
	}
	l := store.Link{Code: code, URL: url, CreatedAt: now}
	f.m[code] = l
	return l, nil
}

func (f *memLinks) Get(_ context.Context, code string) (store.Link, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.m[code]
	if !ok {
		return store.Link{}, store.ErrNotFound
	}
	return l, nil
}

func (f *memLinks) Resolve(_ context.Context, code string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.m[code]
	if !ok {
		return "", store.ErrNotFound
	}
	l.Clicks++
	f.m[code] = l
	return l.URL, nil
}

func (f *memLinks) Delete(_ context.Context, code string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.m[code]; !ok {
		return store.ErrNotFound
	}
	delete(f.m, code)
	return nil
}

func newHandler() *Handler {
	return &Handler{
		Links: &memLinks{m: map[string]store.Link{}},
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:   func() time.Time { return time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC) },
	}
}

func req(route, code, body string) Request {
	r := Request{RouteKey: route, Body: body}
	r.RequestContext.DomainName = "abc123.execute-api.ap-south-1.amazonaws.com"
	if code != "" {
		r.PathParameters = map[string]string{"code": code}
	}
	return r
}

func TestCreateResolveDelete(t *testing.T) {
	h := newHandler()
	ctx := context.Background()

	res, _ := h.Handle(ctx, req("POST /links", "", `{"url":"https://go.dev/","code":"golang"}`))
	if res.StatusCode != 201 {
		t.Fatalf("create: %d %s", res.StatusCode, res.Body)
	}
	var got linkResponse
	if err := json.Unmarshal([]byte(res.Body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ShortURL != "https://abc123.execute-api.ap-south-1.amazonaws.com/golang" {
		t.Errorf("short_url = %q", got.ShortURL)
	}

	res, _ = h.Handle(ctx, req("POST /links", "", `{"url":"https://example.com/","code":"golang"}`))
	if res.StatusCode != 409 {
		t.Errorf("taken code: got %d, want 409", res.StatusCode)
	}

	res, _ = h.Handle(ctx, req("GET /{code}", "golang", ""))
	if res.StatusCode != 302 || res.Headers["Location"] != "https://go.dev/" {
		t.Errorf("redirect: %d %v", res.StatusCode, res.Headers)
	}

	res, _ = h.Handle(ctx, req("GET /links/{code}", "golang", ""))
	if err := json.Unmarshal([]byte(res.Body), &got); err != nil || got.Clicks != 1 {
		t.Errorf("clicks = %d, err %v", got.Clicks, err)
	}

	res, _ = h.Handle(ctx, req("DELETE /links/{code}", "golang", ""))
	if res.StatusCode != 204 {
		t.Errorf("delete: %d", res.StatusCode)
	}
	res, _ = h.Handle(ctx, req("GET /{code}", "golang", ""))
	if res.StatusCode != 404 {
		t.Errorf("after delete: %d", res.StatusCode)
	}
}

func TestBadInput(t *testing.T) {
	h := newHandler()
	cases := []struct {
		body string
		want int
	}{
		{`{"url":"ftp://example.com"}`, 422},
		{`{"url":"https://example.com","code":"links"}`, 422}, // reserved
		{`{"url":"https://example.com","code":"a"}`, 422},     // too short
		{`{"url":`, 400},
		{`{"url":"https://example.com","extra":1}`, 400},
	}
	for _, c := range cases {
		res, _ := h.Handle(context.Background(), req("POST /links", "", c.body))
		if res.StatusCode != c.want {
			t.Errorf("%s: got %d, want %d (%s)", c.body, res.StatusCode, c.want, res.Body)
		}
	}
}

func TestRandomCode(t *testing.T) {
	h := newHandler()
	res, _ := h.Handle(context.Background(), req("POST /links", "", `{"url":"https://example.com/a"}`))
	var got linkResponse
	_ = json.Unmarshal([]byte(res.Body), &got)
	if res.StatusCode != 201 || len(got.Code) != 7 {
		t.Fatalf("got %d code %q", res.StatusCode, got.Code)
	}
	if res.Headers["Location"] != "/links/"+got.Code {
		t.Errorf("Location = %q", res.Headers["Location"])
	}
}

// TestSampleEvent decodes a real-shaped HTTP API v2 event from events/.
func TestSampleEvent(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "events", "get-healthz.json"))
	if err != nil {
		t.Fatal(err)
	}
	var r Request
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	res, _ := newHandler().Handle(context.Background(), r)
	if res.StatusCode != 200 {
		t.Errorf("healthz: %d", res.StatusCode)
	}
}
