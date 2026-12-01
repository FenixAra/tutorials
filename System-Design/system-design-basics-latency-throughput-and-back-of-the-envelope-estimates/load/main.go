// Command load hits one URL with N workers for a fixed time and prints
// throughput and latency, so we can see Little's law on a real server.
//
//	go run ./load -url http://localhost:8080/docs -c 50 -d 10s
package main

import (
	"flag"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "http://localhost:8080/docs", "URL to GET")
	workers := flag.Int("c", 50, "concurrent workers")
	dur := flag.Duration("d", 10*time.Second, "how long to run")
	flag.Parse()

	tr := &http.Transport{MaxIdleConnsPerHost: *workers}
	client := &http.Client{
		Transport:     tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	var mu sync.Mutex
	var all []time.Duration
	errs := 0
	deadline := time.Now().Add(*dur)
	var wg sync.WaitGroup
	for range *workers {
		wg.Go(func() {
			var mine []time.Duration
			bad := 0
			for time.Now().Before(deadline) {
				start := time.Now()
				resp, err := client.Get(*url)
				if err != nil || resp.StatusCode != http.StatusFound {
					bad++
					if resp != nil {
						resp.Body.Close()
					}
					continue
				}
				resp.Body.Close()
				mine = append(mine, time.Since(start))
			}
			mu.Lock()
			all = append(all, mine...)
			errs += bad
			mu.Unlock()
		})
	}
	wg.Wait()

	slices.Sort(all)
	rps := float64(len(all)) / dur.Seconds()
	p50 := all[len(all)/2]
	fmt.Printf("requests %d  errors %d  throughput %.0f req/s\n", len(all), errs, rps)
	fmt.Printf("p50 %v  p99 %v\n", p50, all[len(all)*99/100])
	fmt.Printf("Little's law check: %d workers / %.0f req/s = %v average latency\n",
		*workers, rps, time.Duration(float64(*workers)/rps*float64(time.Second)))
}
