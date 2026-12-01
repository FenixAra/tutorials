// Package config reads shorty's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string        // PORT, default 8080
	DatabaseURL        string        // DATABASE_URL, required
	RedisURL           string        // REDIS_URL, optional; empty disables the cache
	BaseURL            string        // BASE_URL, used to build short_url in responses
	CacheTTL           time.Duration // CACHE_TTL, default 24h
	ClickFlushInterval time.Duration // CLICK_FLUSH_INTERVAL, default 5s
	DBMaxConns         int32         // DB_MAX_CONNS, default 10
	ShutdownTimeout    time.Duration // SHUTDOWN_TIMEOUT, default 20s
	LogLevel           slog.Level    // LOG_LEVEL: debug, info, warn, error
}

// Load reads the environment. getenv is os.Getenv in main and a map in tests.
func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Port:     or(getenv("PORT"), "8080"),
		RedisURL: getenv("REDIS_URL"),
		BaseURL:  getenv("BASE_URL"),
	}
	var errs []error
	c.DatabaseURL = getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.BaseURL == "" {
		c.BaseURL = "http://localhost:" + c.Port
	}
	c.CacheTTL = duration(getenv, "CACHE_TTL", 24*time.Hour, &errs)
	c.ClickFlushInterval = duration(getenv, "CLICK_FLUSH_INTERVAL", 5*time.Second, &errs)
	c.ShutdownTimeout = duration(getenv, "SHUTDOWN_TIMEOUT", 20*time.Second, &errs)

	n, err := strconv.ParseInt(or(getenv("DB_MAX_CONNS"), "10"), 10, 32)
	if err != nil || n < 1 {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS: want a positive number, got %q", getenv("DB_MAX_CONNS")))
	}
	c.DBMaxConns = int32(n)

	if err := c.LogLevel.UnmarshalText([]byte(or(getenv("LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	return c, errors.Join(errs...)
}

// FromEnv is Load(os.Getenv).
func FromEnv() (Config, error) { return Load(os.Getenv) }

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func duration(getenv func(string) string, key string, def time.Duration, errs *[]error) time.Duration {
	v := getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		*errs = append(*errs, fmt.Errorf("%s: want a duration like 5s, got %q", key, v))
		return def
	}
	return d
}
