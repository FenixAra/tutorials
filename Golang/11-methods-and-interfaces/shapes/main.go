package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

func (r Rect) String() string   { return fmt.Sprintf("rect(%gx%g)", r.W, r.H) }
func (c Circle) String() string { return fmt.Sprintf("circle(r=%g)", c.R) }

// compile-time checks
var (
	_ Shape        = Rect{}
	_ Shape        = Circle{}
	_ fmt.Stringer = Rect{}
	_ fmt.Stringer = Circle{}
)

func totalArea(shapes ...Shape) float64 {
	var sum float64
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}, Rect{W: 2, H: 2}}
	for _, s := range shapes {
		fmt.Printf("%-12v area=%6.2f perimeter=%6.2f\n", s, s.Area(), s.Perimeter())
	}
	fmt.Printf("total area %.2f\n", totalArea(shapes...))
}
