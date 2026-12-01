package main

import "fmt"

func main() {
	for i := range 10 {
		if i%2 == 0 {
			continue // skip even numbers
		}
		if i > 7 {
			break // stop the loop completely
		}
		fmt.Println("odd:", i)
	}
}
