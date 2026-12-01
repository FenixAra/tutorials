package main

import (
	"cmp"
	"fmt"
	"strings"
)

func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}

func Filter[T any](in []T, keep func(T) bool) []T {
	var out []T
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func Reduce[T, A any](in []T, start A, f func(A, T) A) A {
	acc := start
	for _, v := range in {
		acc = f(acc, v)
	}
	return acc
}

// Number is a constraint: any type whose underlying type is one of these.
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](in []T) T {
	var total T
	for _, v := range in {
		total += v
	}
	return total
}

func MaxOf[T cmp.Ordered](in ...T) T {
	m := in[0]
	for _, v := range in[1:] {
		m = max(m, v)
	}
	return m
}

type Paise int64 // money in paise, so no float rounding

type Trade struct {
	Symbol string
	Qty    int
	Price  Paise
}

func main() {
	trades := []Trade{
		{"INFY", 10, 152000},
		{"TCS", 2, 345050},
		{"INFY", 5, 151500},
		{"HDFCBANK", 8, 98000},
	}

	infy := Filter(trades, func(t Trade) bool { return t.Symbol == "INFY" })
	values := Map(infy, func(t Trade) Paise { return Paise(t.Qty) * t.Price })
	fmt.Println("INFY values:", values, "total:", Sum(values))

	symbols := Map(trades, func(t Trade) string { return strings.ToLower(t.Symbol) })
	fmt.Println("symbols:", symbols)

	qty := Reduce(trades, 0, func(acc int, t Trade) int { return acc + t.Qty })
	fmt.Println("total qty:", qty)

	fmt.Println(MaxOf(3, 9, 4), MaxOf("apple", "pear", "fig"), MaxOf(2.5, 1.5))
}
