// Command clickreport serves a CSV export of clicks and exposes pprof on a
// separate, local-only port.
package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/* on http.DefaultServeMux
	"os"
	"time"

	"example.com/clickreport/report"
)

func main() {
	clicks := make([]report.Click, 5000)
	start := time.Now().Add(-24 * time.Hour)
	for i := range clicks {
		clicks[i] = report.Click{
			Code:      fmt.Sprintf("c%05d", i%500),
			At:        start.Add(time.Duration(i) * time.Second),
			Country:   "IN",
			UserAgent: "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
		}
	}

	// pprof only on localhost, never on the public port.
	go func() {
		log.Println(http.ListenAndServe("127.0.0.1:6060", nil))
	}()

	render := report.CSV
	if os.Getenv("SLOW") == "1" {
		render = report.CSVSlow
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /export.csv", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		fmt.Fprint(w, render(clicks))
	})
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
