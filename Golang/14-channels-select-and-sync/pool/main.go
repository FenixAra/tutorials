package main

import (
	"crypto/sha256"
	"fmt"
	"sync"
	"time"
)

type result struct {
	id   int
	hash string
}

func work(id int) result {
	// Pretend this is a slow call: an API, a file, a query.
	time.Sleep(50 * time.Millisecond)
	sum := sha256.Sum256(fmt.Appendf(nil, "job-%d", id))
	return result{id: id, hash: fmt.Sprintf("%x", sum[:4])}
}

func main() {
	const workers = 4
	jobs := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for id := range jobs {
				r := work(id)
				fmt.Printf("worker %d did job %d\n", w, id)
				results <- r
			}
		})
	}

	// Close results once every worker has returned.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Feed the jobs, then close so the workers' range loops end.
	go func() {
		for id := range 20 {
			jobs <- id
		}
		close(jobs)
	}()

	start := time.Now()
	count := 0
	for r := range results {
		_ = r
		count++
	}
	fmt.Printf("%d results in %v\n", count, time.Since(start).Round(10*time.Millisecond))
}
