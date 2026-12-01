package main

import "fmt"

func double(nums [3]int) {
	for i := range nums {
		nums[i] *= 2
	}
	fmt.Println("inside double:", nums)
}

func main() {
	var scores [3]int
	fmt.Println(scores, len(scores))

	primes := [5]int{2, 3, 5, 7, 11}
	days := [...]string{"Mon", "Tue", "Wed"}
	fmt.Println(primes, days, len(days))

	a := [3]int{1, 2, 3}
	b := a // b is a full copy
	b[0] = 100
	fmt.Println("a:", a, "b:", b)

	double(a)
	fmt.Println("after double:", a)

	fmt.Println("equal?", a == [3]int{1, 2, 3})
}
