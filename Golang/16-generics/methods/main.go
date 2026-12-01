// Go 1.27: methods can have their own type parameters.
package main

import (
	"fmt"
	"strconv"
)

type List[T any] struct {
	items []T
}

func (l List[T]) Map[U any](f func(T) U) List[U] {
	out := List[U]{items: make([]U, 0, len(l.items))}
	for _, v := range l.items {
		out.items = append(out.items, f(v))
	}
	return out
}

func main() {
	nums := List[int]{items: []int{1, 2, 3}}
	strs := nums.Map(func(n int) string { return "#" + strconv.Itoa(n*10) })
	fmt.Println(strs.items)
}
