package main

import (
	"fmt"
	"slices"
)

func main() {
	all := []string{"a", "b", "c", "d"}
	first := all[:2]
	first = append(first, "X")
	fmt.Println("all:  ", all)
	fmt.Println("first:", first)

	// Fix 1: full slice expression caps the capacity.
	all = []string{"a", "b", "c", "d"}
	safe := all[:2:2]
	safe = append(safe, "X")
	fmt.Println("all:  ", all, "safe:", safe)

	// Fix 2: clone before you change it.
	all = []string{"a", "b", "c", "d"}
	own := slices.Clone(all[:2])
	own = append(own, "X")
	fmt.Println("all:  ", all, "own: ", own)

	// The other half of the gotcha: append inside a function.
	tags := make([]string, 0, 10)
	addTag(tags, "go")
	fmt.Println("tags after addTag:", tags, len(tags))
	tags = addTagFixed(tags, "go")
	fmt.Println("tags after addTagFixed:", tags, len(tags))
}

func addTag(tags []string, t string) {
	tags = append(tags, t)
}

func addTagFixed(tags []string, t string) []string {
	return append(tags, t)
}
