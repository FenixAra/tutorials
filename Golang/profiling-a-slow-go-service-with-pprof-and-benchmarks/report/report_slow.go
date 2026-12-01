// Package report turns click events into a CSV export.
package report

import (
	"fmt"
	"regexp"
	"time"
)

// Click is one redirect served for a short link.
type Click struct {
	Code      string
	At        time.Time
	Country   string
	UserAgent string
}

// CSVSlow is the first version, kept to compare output. It works, it is just wasteful.
func CSVSlow(clicks []Click) string {
	out := "code,at,country,browser\n"
	for _, c := range clicks {
		re := regexp.MustCompile(`(Firefox|Chrome|Safari|curl)/[0-9.]+`)
		browser := re.FindString(c.UserAgent)
		if browser == "" {
			browser = "other"
		}
		out += fmt.Sprintf("%s,%s,%s,%s\n", c.Code, c.At.UTC().Format(time.RFC3339), c.Country, browser)
	}
	return out
}
