package main

import "fmt"

func main() {
	nums := []int{10, 20, 30, 40, 50}
	part := nums[1:3]
	fmt.Println(part, "len", len(part), "cap", cap(part))

	buf := make([]int, 0, 4)
	fmt.Println(buf, "len", len(buf), "cap", cap(buf))

	var s []int
	prev := cap(s)
	for i := range 2000 {
		s = append(s, i)
		if cap(s) != prev {
			fmt.Printf("len %4d  cap %4d -> %4d\n", len(s), prev, cap(s))
			prev = cap(s)
		}
	}
}
