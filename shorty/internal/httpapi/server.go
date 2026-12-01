// Package httpapi is shorty's HTTP layer, built on net/http only.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/fenixara/shorty/internal/db"
)

// LinkService is what the handlers need from internal/links.
type LinkService interface {
	Create(ctx context.Context, rawURL, code string) (db.Link, error)
	Resolve(ctx context.Context, code string) (string, error)
	Get(ctx context.Context, code string) (db.Link, error)
	Delete(ctx context.Context, code string) error
}

// Pinger is anything /readyz should check (Postgres pool, Redis).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Check is one dependency for /readyz. Only a failing Required check makes
// shorty "not ready": without Redis it still works, just slower.
type Check struct {
	Name     string
	Pinger   Pinger
	Required bool
}

type Server struct {
	links   LinkService
	baseURL string
	log     *slog.Logger
	checks  []Check
}

func NewServer(links LinkService, baseURL string, log *slog.Logger, checks []Check) *Server {
	return &Server{links: links, baseURL: baseURL, log: log, checks: checks}
}

// Handler returns the routes wrapped in middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)

	mux.HandleFunc("POST /links", s.createLink)
	mux.HandleFunc("GET /links/{code}", s.getLink)
	mux.HandleFunc("DELETE /links/{code}", s.deleteLink)

	mux.HandleFunc("GET /{code}", s.redirect)

	// requestID runs first so the logger and recoverer can use the ID;
	// recoverer sits inside the logger so a panic is logged as a 500.
	return chain(mux,
		requestID,
		logRequests(s.log),
		recoverer(s.log),
	)
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	status := map[string]string{}
	code := http.StatusOK
	for _, c := range s.checks {
		if err := c.Pinger.Ping(ctx); err != nil {
			status[c.Name] = "down: " + err.Error()
			if c.Required {
				code = http.StatusServiceUnavailable
			}
			continue
		}
		status[c.Name] = "ok"
	}
	writeJSON(w, code, status)
}
