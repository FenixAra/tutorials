package report

import (
	"fmt"
	"testing"
	"time"
)

var agents = []string{
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"curl/8.7.1",
	"Googlebot",
}

func sample(n int) []Click {
	start := time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)
	clicks := make([]Click, n)
	for i := range clicks {
		clicks[i] = Click{
			Code:      fmt.Sprintf("c%05d", i%500),
			At:        start.Add(time.Duration(i) * time.Second),
			Country:   []string{"IN", "US", "DE", "SG"}[i%4],
			UserAgent: agents[i%len(agents)],
		}
	}
	return clicks
}

func TestSameOutput(t *testing.T) {
	clicks := sample(1000)
	if CSV(clicks) != CSVSlow(clicks) {
		t.Fatal("CSV and CSVSlow differ")
	}
}

func BenchmarkCSV(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		clicks := sample(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for b.Loop() {
				CSV(clicks)
			}
		})
	}
}
