// Command loadgen sends GET requests at a fixed rate and prints a summary.
//
//	loadgen -url https://sho.example.com/golang -rps 300 -duration 10m
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/fenixara/ecs-autoscaling/load"
)

func main() {
	url := flag.String("url", "", "URL to GET")
	rps := flag.Int("rps", 50, "requests per second")
	dur := flag.Duration("duration", time.Minute, "how long to run")
	flag.Parse()
	if *url == "" {
		fmt.Fprintln(os.Stderr, "-url is required")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	c := load.NewClient(*rps)
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse } // count shorty's 302s, don't follow them
	res := load.Run(ctx, load.Config{URL: *url, RPS: *rps, Duration: *dur, Client: c})
	fmt.Printf("sent %d  status %v  p50 %v  p95 %v  p99 %v\n", res.Sent, res.Status,
		res.Percentile(50).Round(time.Millisecond), res.Percentile(95).Round(time.Millisecond), res.Percentile(99).Round(time.Millisecond))
}
