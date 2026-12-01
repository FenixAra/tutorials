// Exercise solution: GroupBy and Keys.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func GroupBy[T any, K comparable](in []T, key func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, v := range in {
		k := key(v)
		out[k] = append(out[k], v)
	}
	return out
}

func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	return slices.Sorted(maps.Keys(m))
}

type Order struct {
	Symbol string
	Qty    int
}

func main() {
	orders := []Order{{"TCS", 2}, {"INFY", 10}, {"TCS", 1}, {"HDFCBANK", 8}}
	bySym := GroupBy(orders, func(o Order) string { return o.Symbol })
	for _, sym := range SortedKeys(bySym) {
		fmt.Println(sym, bySym[sym])
	}
}
