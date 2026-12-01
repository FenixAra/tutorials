package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	text := "the build failed so we ran the build again and the build passed"
	counts := map[string]int{}
	for _, w := range strings.Fields(text) {
		counts[w]++ // a new word starts from the zero value, 0
	}

	words := slices.Collect(maps.Keys(counts))
	slices.SortFunc(words, func(a, b string) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a] // most used first
		}
		return strings.Compare(a, b)
	})
	for _, w := range words[:4] {
		fmt.Println(counts[w], w)
	}
}
