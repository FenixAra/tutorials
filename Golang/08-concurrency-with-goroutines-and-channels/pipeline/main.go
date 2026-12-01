package main

import "fmt"

// Stage 1: send numbers into a channel.
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// Stage 2: read numbers, send their squares.
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func main() {
	// Stage 3: main reads the final values.
	for v := range square(square(generate(1, 2, 3, 4))) {
		fmt.Println(v)
	}
}
