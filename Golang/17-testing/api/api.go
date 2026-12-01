// Package api serves redirects for short codes.
package api

import (
	"net/http"
	"sync"
)

type Server struct {
	links map[string]string // code -> long URL

	mu   sync.Mutex
	hits map[string]int
}

func NewServer(links map[string]string) *Server {
	return &Server{links: links, hits: map[string]int{}}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", s.redirect)
	return mux
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	long, ok := s.links[code]
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	s.hits[code]++
	s.mu.Unlock()
	http.Redirect(w, r, long, http.StatusFound)
}

func (s *Server) Hits(code string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[code]
}
