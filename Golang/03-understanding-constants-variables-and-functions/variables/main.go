package main

import "fmt"

var appName = "basics" // package level: var is required here

func main() {
	var name string = "Ravi"
	var age int = 30
	var balance float64 = 1000.00

	city := "Chennai" // short form, only inside functions
	count := 3        // Go picks int
	price := 99.5     // Go picks float64

	fmt.Println(appName, name, age, balance)
	fmt.Printf("city=%s count=%T price=%T\n", city, count, price)

	// Declared without a value: you get the zero value.
	var n int
	var s string
	var ok bool
	var f float64
	fmt.Printf("zero values: n=%d s=%q ok=%t f=%g\n", n, s, ok, f)

	// Several at once, and a swap without a temp variable.
	x, y := 1, 2
	x, y = y, x
	fmt.Println("after swap:", x, y)

	// Shadowing: this inner count is a new variable.
	if count := 10; count > 5 {
		fmt.Println("inner count:", count)
	}
	fmt.Println("outer count:", count)
}
