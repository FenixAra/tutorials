package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type link struct {
	Code   string
	Clicks int
}

func main() {
	langs := []string{"python", "go", "rust", "go", "dart"}
	fmt.Println(slices.Contains(langs, "go"), slices.Index(langs, "rust"), slices.Index(langs, "java"))

	slices.Sort(langs)
	fmt.Println(langs)
	langs = slices.Compact(langs)
	fmt.Println(langs)

	i, found := slices.BinarySearch(langs, "python")
	fmt.Println("python at", i, found)

	langs = slices.Insert(langs, 1, "c")
	langs = slices.Delete(langs, 0, 1)
	fmt.Println(langs, slices.Max(langs))

	links := []link{{"abc", 12}, {"xyz", 40}, {"k9", 12}, {"go1", 3}}
	slices.SortFunc(links, func(a, b link) int {
		return cmp.Or(
			cmp.Compare(b.Clicks, a.Clicks), // most clicks first
			strings.Compare(a.Code, b.Code),
		)
	})
	fmt.Println(links)

	idx := slices.IndexFunc(links, func(l link) bool { return l.Clicks < 10 })
	fmt.Println("first under 10 clicks:", idx, links[idx].Code)

	links = slices.DeleteFunc(links, func(l link) bool { return l.Clicks < 10 })
	fmt.Println(len(links), links)
}
