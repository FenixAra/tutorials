package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	start := time.Now()
	ticks := 0
	for {
		<-ticker.C
		ticks++
		fmt.Printf("tick %d after %dms\n", ticks, time.Since(start).Round(100*time.Millisecond).Milliseconds())
		if ticks == 3 {
			break
		}
	}
	fmt.Println("stopped after", ticks, "ticks")
}
