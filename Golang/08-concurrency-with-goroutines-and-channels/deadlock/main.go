package main

import "fmt"

func main() {
	ch := make(chan int)
	ch <- 1 // blocks forever: nobody is receiving
	fmt.Println(<-ch)
}
