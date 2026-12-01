package main

import "fmt"

func main() {
	x := 10
	p := &x
	fmt.Println("x =", x)
	fmt.Println("p points to", *p)
	fmt.Printf("p is a %T\n", p)

	*p = 25
	fmt.Println("x is now", x)

	q := p
	*q++
	fmt.Println("x after *q++ =", x, "same pointer?", p == q)
}
