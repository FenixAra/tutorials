// Package config reads settings from environment variables.
package config

import "os"

type Config struct {
	Addr   string // where the HTTP server listens
	DBPath string // SQLite file
}

func Load() Config {
	return Config{
		Addr:   getenv("ADDR", ":8080"),
		DBPath: getenv("DB_PATH", "shop.db"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
