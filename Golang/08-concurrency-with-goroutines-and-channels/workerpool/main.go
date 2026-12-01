package main

import (
	"fmt"
	"sync"
	"time"
)

type result struct {
	job, worker, square int
}

func worker(id int, jobs <-chan int, results chan<- result) {
	for j := range jobs {
		time.Sleep(100 * time.Millisecond) // pretend this is slow work
		results <- result{job: j, worker: id, square: j * j}
	}
}

func main() {
	start := time.Now()
	jobs := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Go(func() { worker(w, jobs, results) })
	}

	go func() {
		for j := 1; j <= 9; j++ {
			jobs <- j
		}
		close(jobs) // workers stop when jobs is drained
	}()

	go func() {
		wg.Wait()
		close(results) // all workers are done
	}()

	sum := 0
	for r := range results {
		fmt.Printf("job %d by worker %d = %d\n", r.job, r.worker, r.square)
		sum += r.square
	}
	fmt.Println("sum:", sum, "took:", time.Since(start).Round(100*time.Millisecond))
}
