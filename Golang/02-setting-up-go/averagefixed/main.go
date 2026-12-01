// averagefixed converts to float64 before dividing.
package main

import "fmt"

func average(nums []int) float64 {
	total := 0
	for _, n := range nums {
		total += n
	}
	return float64(total) / float64(len(nums))
}

func main() {
	marks := []int{72, 85, 90}
	fmt.Println("average:", average(marks))
}
