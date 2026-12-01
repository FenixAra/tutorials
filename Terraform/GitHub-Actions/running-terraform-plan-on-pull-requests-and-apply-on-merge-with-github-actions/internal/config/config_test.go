package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.BaseURL != "http://localhost:8080" || c.CacheTTL != 24*time.Hour || c.DBMaxConns != 10 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadErrors(t *testing.T) {
	_, err := Load(env(map[string]string{"CACHE_TTL": "soon", "DB_MAX_CONNS": "0"}))
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"DATABASE_URL", "CACHE_TTL", "DB_MAX_CONNS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}
