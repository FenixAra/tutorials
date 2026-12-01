package main

import "fmt"

func main() {
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)
	n := copy(dst, src)
	fmt.Println("copied", n, "dst", dst)

	// copy works on overlapping slices too: shift left by one
	copy(src, src[1:])
	src = src[:len(src)-1]
	fmt.Println("shifted", src)

	var empty []int
	fmt.Println("copy into nil:", copy(empty, src))
}
