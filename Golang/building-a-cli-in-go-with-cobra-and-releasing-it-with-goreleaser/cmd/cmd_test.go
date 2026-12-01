package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeShorty answers like the shorty API for one link, "docs".
func fakeShorty(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ URL, Code string }
		json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"code": req.Code, "url": req.URL, "short_url": "http://sho.rt/" + req.Code, "clicks": 0,
		})
	})
	mux.HandleFunc("GET /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("code") != "docs" {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "link not found"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"code": "docs", "url": "https://example.com/docs", "short_url": "http://sho.rt/docs", "clicks": 42,
		})
	})
	mux.HandleFunc("DELETE /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRoot(BuildInfo{Version: "1.2.3", Commit: "abc123", Date: "2026-11-19"})
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestCommands(t *testing.T) {
	srv := fakeShorty(t)
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{"create", []string{"create", "https://example.com/docs", "--code", "docs", "--api", srv.URL}, "http://sho.rt/docs -> https://example.com/docs (0 clicks)", false},
		{"get", []string{"get", "docs", "--api", srv.URL}, "(42 clicks)", false},
		{"get json", []string{"get", "docs", "--json", "--api", srv.URL}, `"clicks": 42`, false},
		{"not found", []string{"get", "nope", "--api", srv.URL}, "link not found", true},
		{"delete alias", []string{"rm", "docs", "--api", srv.URL}, "deleted docs", false},
		{"missing arg", []string{"create"}, "accepts 1 arg(s), received 0", true},
		{"version", []string{"version"}, "shortyctl 1.2.3 (commit abc123, built 2026-11-19)", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(t, tt.args...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !strings.Contains(out, tt.want) {
				t.Fatalf("output %q does not contain %q", out, tt.want)
			}
		})
	}
}

func TestGetNotFound(t *testing.T) {
	srv := fakeShorty(t) // httptest server that knows only the code "docs"
	out, err := run(t, "get", "nope", "--api", srv.URL)
	if err == nil || !strings.Contains(out, "link not found") {
		t.Fatalf("got %q, %v", out, err)
	}
}
