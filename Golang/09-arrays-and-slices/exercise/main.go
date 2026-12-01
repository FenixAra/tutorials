package main

import "fmt"

// chunk splits s into pieces of at most n elements.
// The pieces must not share a backing array with s.
func chunk(s []int, n int) [][]int {
	var out [][]int
	for len(s) > 0 {
		end := min(n, len(s))
		piece := make([]int, end)
		copy(piece, s[:end])
		out = append(out, piece)
		s = s[end:]
	}
	return out
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7}
	parts := chunk(nums, 3)
	fmt.Println(parts)
	parts[0][0] = 99
	fmt.Println(nums)
}
