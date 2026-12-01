package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxKey int

const requestIDKey ctxKey = 0

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = strconv.FormatInt(time.Now().UnixNano(), 36)
		}
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

type server struct {
	db *pgxpool.Pool
}

// GET /report?sleep=3 runs a query that takes "sleep" seconds.
func (s *server) report(w http.ResponseWriter, r *http.Request) {
	secs, _ := strconv.ParseFloat(r.URL.Query().Get("sleep"), 64)

	// The query gets at most 2 seconds, and less if the client goes away.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	start := time.Now()
	var n int
	err := s.db.QueryRow(ctx, "SELECT 42 FROM pg_sleep($1)", secs).Scan(&n)
	took := time.Since(start).Round(10 * time.Millisecond)

	// Audit log must be written even if the request was cancelled.
	go audit(context.WithoutCancel(ctx), requestID(ctx), err)

	switch {
	case errors.Is(err, context.DeadlineExceeded):
		log.Printf("[%s] query timed out after %v", requestID(ctx), took)
		http.Error(w, "report took too long", http.StatusGatewayTimeout)
		return
	case errors.Is(err, context.Canceled):
		log.Printf("[%s] client went away after %v", requestID(ctx), took)
		return
	case err != nil:
		log.Printf("[%s] query failed: %v", requestID(ctx), err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	log.Printf("[%s] query ok in %v", requestID(ctx), took)
	fmt.Fprintf(w, "report ready: %d\n", n)
}

func audit(ctx context.Context, id string, err error) {
	// ctx is never cancelled here, but still carries the request ID.
	time.Sleep(50 * time.Millisecond)
	log.Printf("[%s] audit written (ctx.Err=%v, query err=%v)", requestID(ctx), ctx.Err(), err)
}

func main() {
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	s := &server{db: pool}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /report", s.report)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, withRequestID(mux)))
}
