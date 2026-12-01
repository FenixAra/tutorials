// average has a small bug on purpose, so we can find it with Delve.
package main

import "fmt"

func average(nums []int) float64 {
	total := 0
	for _, n := range nums {
		total += n
	}
	avg := total / len(nums)
	return float64(avg)
}

func main() {
	marks := []int{72, 85, 90}
	fmt.Println("average:", average(marks))
}
