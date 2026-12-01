//go:build e2e

// Package e2e talks to a running shorty over HTTP. Run it with the compose
// stack up: SHORTY_E2E_URL=http://api:8080 go test -tags e2e ./e2e/
package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type link struct {
	Code   string `json:"code"`
	URL    string `json:"url"`
	Clicks int64  `json:"clicks"`
}

// No redirects followed: we want to see the 302 itself.
var client = &http.Client{
	Timeout: 5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func baseURL(t *testing.T) string {
	u := os.Getenv("SHORTY_E2E_URL")
	if u == "" {
		t.Skip("SHORTY_E2E_URL not set")
	}
	return strings.TrimRight(u, "/")
}

func TestCreateRedirectCount(t *testing.T) {
	base := baseURL(t)
	code := fmt.Sprintf("e2e-%d", time.Now().UnixNano()%1_000_000)

	body := fmt.Sprintf(`{"url":"https://go.dev/","code":%q}`, code)
	resp, err := client.Post(base+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /links: got %d, want 201", resp.StatusCode)
	}
	t.Cleanup(func() {
		req, _ := http.NewRequest(http.MethodDelete, base+"/links/"+code, nil)
		if r, err := client.Do(req); err == nil {
			r.Body.Close()
		}
	})

	for i := 0; i < 3; i++ {
		resp, err := client.Get(base + "/" + code)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusFound {
			t.Fatalf("GET /%s: got %d, want 302", code, resp.StatusCode)
		}
		if got := resp.Header.Get("Location"); got != "https://go.dev/" {
			t.Fatalf("Location: got %q", got)
		}
	}

	// Clicks are flushed to Postgres in the background, so poll for a while.
	deadline := time.Now().Add(10 * time.Second)
	for {
		var l link
		resp, err := client.Get(base + "/links/" + code)
		if err != nil {
			t.Fatal(err)
		}
		err = json.NewDecoder(resp.Body).Decode(&l)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if l.Clicks == 3 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("clicks: got %d after 10s, want 3", l.Clicks)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func TestUnknownCodeIs404(t *testing.T) {
	base := baseURL(t)
	resp, err := client.Get(base + "/no-such-code")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("got %d, want 404", resp.StatusCode)
	}
}
