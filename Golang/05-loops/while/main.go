package main

import "fmt"

func main() {
	balance := 100.0
	for balance > 0 {
		balance -= 30
		fmt.Println("remaining balance:", balance)
	}

	n, steps := 27, 0
	for n != 1 {
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	fmt.Println("27 reaches 1 in", steps, "steps")
}
