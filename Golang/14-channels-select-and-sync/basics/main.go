package main

import (
	"fmt"
	"time"
)

func main() {
	// Unbuffered: the send waits until someone receives.
	done := make(chan string)
	go func() {
		time.Sleep(100 * time.Millisecond)
		done <- "worker finished"
	}()
	fmt.Println(<-done)

	// Buffered: sends don't block until the buffer is full.
	jobs := make(chan int, 3)
	jobs <- 1
	jobs <- 2
	jobs <- 3
	fmt.Println("len:", len(jobs), "cap:", cap(jobs))

	// Closing tells the receiver no more values are coming.
	close(jobs)
	for j := range jobs {
		fmt.Println("job", j)
	}
	v, ok := <-jobs
	fmt.Println("after close:", v, ok)

	// select with a timeout.
	slow := make(chan string)
	go func() {
		time.Sleep(2 * time.Second)
		slow <- "too late"
	}()
	select {
	case msg := <-slow:
		fmt.Println(msg)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("timed out after 500ms")
	}

	// select with default never blocks.
	ch := make(chan int)
	select {
	case n := <-ch:
		fmt.Println("got", n)
	default:
		fmt.Println("nothing ready, moving on")
	}
}
