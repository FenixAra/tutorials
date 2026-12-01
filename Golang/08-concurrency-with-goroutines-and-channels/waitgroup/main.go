package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) // before the go statement
		go func() {
			defer wg.Done()
			time.Sleep(time.Duration(4-i) * 50 * time.Millisecond)
			fmt.Println("worker", i, "done")
		}()
	}
	wg.Wait()
	fmt.Println("all 3 workers finished")

	// Since Go 1.25, wg.Go does Add, go and Done for you.
	words := []string{"go", "gin", "gorm"}
	lengths := make([]int, len(words))
	var wg2 sync.WaitGroup
	for i, w := range words {
		wg2.Go(func() {
			lengths[i] = len(w) // each goroutine writes its own index
		})
	}
	wg2.Wait()
	fmt.Println(words, lengths)
}
