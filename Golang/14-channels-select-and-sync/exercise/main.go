// Exercise solution: a pool that stops early when a deadline passes.
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	jobs := make(chan int)
	results := make(chan int)
	stop := make(chan struct{})

	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for id := range jobs {
				time.Sleep(100 * time.Millisecond)
				select {
				case results <- id * id:
				case <-stop:
					return
				}
			}
		})
	}

	go func() {
		defer close(jobs)
		for id := range 50 {
			select {
			case jobs <- id:
			case <-stop:
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	deadline := time.After(350 * time.Millisecond)
	sum, count := 0, 0
loop:
	for {
		select {
		case r, ok := <-results:
			if !ok {
				break loop
			}
			sum += r
			count++
		case <-deadline:
			close(stop)
			break loop
		}
	}
	fmt.Printf("got %d results before the deadline, sum %d\n", count, sum)
}
