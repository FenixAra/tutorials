package api

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return NewServer(map[string]string{
		"abc": "https://example.com/a/very/long/path",
	})
}

func assertStatus(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

func TestRedirect(t *testing.T) {
	s := newTestServer(t)
	h := s.Handler()

	t.Run("known code", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/abc", nil)
		h.ServeHTTP(rec, req)

		assertStatus(t, rec.Code, http.StatusFound)
		if loc := rec.Header().Get("Location"); loc != "https://example.com/a/very/long/path" {
			t.Errorf("Location = %q", loc)
		}
	})

	t.Run("unknown code", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/nope", nil))
		assertStatus(t, rec.Code, http.StatusNotFound)
	})
}

func TestRedirectOverHTTP(t *testing.T) {
	s := newTestServer(t)
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)

	client := srv.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // don't follow, we want to see the 302
	}

	req, _ := http.NewRequestWithContext(t.Context(), "GET", srv.URL+"/abc", nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	assertStatus(t, resp.StatusCode, http.StatusFound)
}

func TestConcurrentHits(t *testing.T) {
	s := newTestServer(t)
	h := s.Handler()

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/abc", nil))
		})
	}
	wg.Wait()
	if got := s.Hits("abc"); got != 50 {
		t.Errorf("hits = %d, want 50", got)
	}
}
