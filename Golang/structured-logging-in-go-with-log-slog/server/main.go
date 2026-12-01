package main

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"time"

	"example.com/slogdemo/logging"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func requestIDs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			b := make([]byte, 8)
			rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(logging.WithRequestID(r.Context(), id)))
	})
}

func accessLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)

		level := slog.LevelInfo
		if sw.status >= 500 {
			level = slog.LevelError
		}
		log.LogAttrs(r.Context(), level, "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", sw.status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
	})
}

func main() {
	log := logging.New(os.Stdout, os.Getenv("LOG_LEVEL"), os.Getenv("LOG_FORMAT"))
	slog.SetDefault(log)

	links := map[string]string{"abc": "https://example.com/a/very/long/path"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		long, ok := links[code]
		if !ok {
			log.DebugContext(r.Context(), "code not found", "code", code)
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, long, http.StatusFound)
	})
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		log.InfoContext(r.Context(), "login attempt",
			"user", r.FormValue("user"),
			"password", r.FormValue("password"),
			"authorization", r.Header.Get("Authorization"),
		)
		w.WriteHeader(http.StatusNoContent)
	})
	// Change the level without a restart. Protect this in real life.
	mux.HandleFunc("PUT /admin/loglevel", func(w http.ResponseWriter, r *http.Request) {
		if err := logging.Level.UnmarshalText([]byte(r.URL.Query().Get("level"))); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.WarnContext(r.Context(), "log level changed", "log_level", logging.Level.Level().String())
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Info("listening", "addr", addr, "log_level", logging.Level.Level().String())
	if err := http.ListenAndServe(addr, requestIDs(accessLog(log, mux))); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
