package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
)

// MustCompile panics, which is fine at start-up with a constant pattern.
var codeRe = regexp.MustCompile(`^[a-zA-Z0-9]{3,16}$`)

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic in %s %s: %v", r.Method, r.URL.Path, v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	fmt.Println(codeRe.MatchString("abc123"), codeRe.MatchString("a"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		m[r.PathValue("code")] = "oops" // assignment to entry in nil map
	})

	rec := httptest.NewRecorder()
	recoverer(mux).ServeHTTP(rec, httptest.NewRequest("GET", "/links/abc", nil))
	fmt.Println("status:", rec.Code, "body:", rec.Body.String())
}
