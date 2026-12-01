package main

import (
	"fmt"
	"time"
)

func say(name string, times int, gap time.Duration) {
	for i := 1; i <= times; i++ {
		fmt.Println(name, i)
		time.Sleep(gap)
	}
}

func main() {
	go say("goroutine", 3, 100*time.Millisecond) // runs in the background
	say("main", 2, 60*time.Millisecond)          // runs in main itself
	fmt.Println("main is done")
	// main returns here and the program exits.
	// The goroutine never gets to print "goroutine 3".
}
