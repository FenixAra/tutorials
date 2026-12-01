package main

import "fmt"

func main() {
	jobs := make(chan int, 3)
	jobs <- 1
	jobs <- 2
	// Forgot close(jobs): range waits forever after the second value.
	for j := range jobs {
		fmt.Println("job", j)
	}
}
