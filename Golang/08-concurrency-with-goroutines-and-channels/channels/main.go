package main

import "fmt"

func main() {
	// Unbuffered: the send waits until someone receives.
	ch := make(chan string)
	go func() {
		ch <- "hello from a goroutine"
	}()
	msg := <-ch
	fmt.Println(msg)

	// Buffered: up to 3 values can sit in the channel.
	jobs := make(chan int, 3)
	jobs <- 1
	jobs <- 2
	jobs <- 3
	fmt.Println("waiting in buffer:", len(jobs), "of", cap(jobs))

	close(jobs) // no more sends
	for j := range jobs {
		fmt.Println("got job", j)
	}

	v, ok := <-jobs
	fmt.Println("after close:", v, ok)
}
