package main

import "fmt"

func shipping(total int) int {
	switch {
	case total >= 999:
		return 0
	case total >= 499:
		return 40
	default:
		return 80
	}
}

func main() {
	for _, total := range []int{250, 499, 1200} {
		fmt.Printf("order Rs %d -> shipping Rs %d\n", total, shipping(total))
	}
}
