package report

import (
	"regexp"
	"strings"
	"time"
)

var browserRE = regexp.MustCompile(`(Firefox|Chrome|Safari|curl)/[0-9.]+`)

// CSV writes the export with one growing buffer.
func CSV(clicks []Click) string {
	var b strings.Builder
	b.Grow(len(clicks) * 64)
	b.WriteString("code,at,country,browser\n")
	var ts [32]byte
	for _, c := range clicks {
		browser := browserRE.FindString(c.UserAgent)
		if browser == "" {
			browser = "other"
		}
		b.WriteString(c.Code)
		b.WriteByte(',')
		b.Write(c.At.UTC().AppendFormat(ts[:0], time.RFC3339))
		b.WriteByte(',')
		b.WriteString(c.Country)
		b.WriteByte(',')
		b.WriteString(browser)
		b.WriteByte('\n')
	}
	return b.String()
}
