package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n[key]++
}

func main() {
	// Broken version: many goroutines writing one int.
	var wg sync.WaitGroup
	hits := 0
	for range 1000 {
		wg.Go(func() {
			hits++
		})
	}
	wg.Wait()
	fmt.Println("unsafe hits:", hits)

	// Fixed version with a mutex.
	c := Counter{n: map[string]int{}}
	for i := range 1000 {
		wg.Go(func() {
			if i%2 == 0 {
				c.Inc("even")
			} else {
				c.Inc("odd")
			}
		})
	}
	wg.Wait()
	fmt.Println("safe counts:", c.n)
}
