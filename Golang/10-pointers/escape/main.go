package main

import "fmt"

type point struct{ X, Y int }

func sum(p point) int {
	return p.X + p.Y
}

func newPoint(x, y int) *point {
	p := point{X: x, Y: y}
	return &p
}

func main() {
	a := point{1, 2}
	total := sum(a)
	b := newPoint(3, 4)
	println(total, b.X)
	fmt.Println(a)
}
