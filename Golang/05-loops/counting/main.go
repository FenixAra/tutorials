package main

import "fmt"

func main() {
	for i := 0; i < 3; i++ {
		fmt.Println("classic loop, i =", i)
	}

	// Go 1.22+: range over an integer
	for i := range 3 {
		fmt.Println("range 3, i =", i)
	}

	sum := 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Println("sum of 1 to 100 =", sum)
}
