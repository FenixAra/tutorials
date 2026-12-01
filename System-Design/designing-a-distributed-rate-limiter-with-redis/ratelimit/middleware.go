package ratelimit

import (
	"math"
	"net/http"
	"strconv"
)

// Middleware limits requests per key. keyFn usually returns the API key or
// user ID; fall back to the client IP only for anonymous traffic.
func (l *Limiter) Middleware(keyFn func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res, err := l.Allow(r.Context(), keyFn(r))
		if err != nil {
			http.Error(w, "request cancelled", http.StatusServiceUnavailable)
			return
		}
		if !res.Degraded {
			w.Header().Set("RateLimit-Remaining", strconv.FormatInt(res.Remaining, 10))
		}
		if !res.Allowed {
			secs := int(math.Ceil(res.RetryAfter.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(max(1, secs)))
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
