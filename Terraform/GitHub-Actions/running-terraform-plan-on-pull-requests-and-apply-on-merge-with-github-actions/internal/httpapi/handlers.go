package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/fenixara/shorty/internal/db"
	"github.com/fenixara/shorty/internal/links"
	"github.com/fenixara/shorty/internal/shortcode"
)

type createLinkRequest struct {
	URL  string `json:"url"`
	Code string `json:"code,omitempty"`
}

type linkResponse struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	ShortURL  string    `json:"short_url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) toResponse(l db.Link) linkResponse {
	return linkResponse{
		Code:      l.Code,
		URL:       l.URL,
		ShortURL:  strings.TrimRight(s.baseURL, "/") + "/" + l.Code,
		Clicks:    l.Clicks,
		CreatedAt: l.CreatedAt,
	}
}

func (s *Server) createLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createLinkRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	l, err := s.links.Create(r.Context(), req.URL, req.Code)
	if err != nil {
		s.handleError(w, r, err)
		return
	}
	w.Header().Set("Location", "/links/"+l.Code)
	writeJSON(w, http.StatusCreated, s.toResponse(l))
}

func (s *Server) getLink(w http.ResponseWriter, r *http.Request) {
	l, err := s.links.Get(r.Context(), r.PathValue("code"))
	if err != nil {
		s.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.toResponse(l))
}

func (s *Server) deleteLink(w http.ResponseWriter, r *http.Request) {
	if err := s.links.Delete(r.Context(), r.PathValue("code")); err != nil {
		s.handleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	target, err := s.links.Resolve(r.Context(), r.PathValue("code"))
	if err != nil {
		s.handleError(w, r, err)
		return
	}
	// 302, not 301: browsers cache a 301 forever and we would stop seeing clicks.
	w.Header().Set("Cache-Control", "private, max-age=0")
	http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // redirecting is the whole job; Create only accepts http(s) URLs
}

// handleError maps service errors to status codes. Unknown errors are 500
// and their text is logged, never sent to the client.
func (s *Server) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, links.ErrNotFound):
		writeError(w, http.StatusNotFound, "link not found")
	case errors.Is(err, links.ErrCodeTaken):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, links.ErrInvalidURL),
		errors.Is(err, shortcode.ErrTooShort),
		errors.Is(err, shortcode.ErrBadChar),
		errors.Is(err, shortcode.ErrReserved):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		s.log.ErrorContext(r.Context(), "request failed", "err", err, "request_id", RequestIDFrom(r.Context()))
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
