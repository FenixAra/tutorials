package main

import (
	"fmt"
	"sync"
)

func main() {
	count := 0
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 1000 {
				count++ // read, add, write: not safe from many goroutines
			}
		})
	}
	wg.Wait()
	fmt.Println("expected 10000, got", count)
}
