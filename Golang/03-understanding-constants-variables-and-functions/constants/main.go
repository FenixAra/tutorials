package main

import "fmt"

const Pi = 3.14159
const MaxRetries = 10
const DefaultPort = 8080

// A typed constant: always an int64, never converted for you.
const TimeoutSeconds int64 = 30

// iota counts up inside a const block: 0, 1, 2 ...
const (
	Pending = iota
	Running
	Done
)

func main() {
	var small float32 = 2
	var large float64 = 2
	a32 := Pi * small * small // Pi becomes a float32 here
	a64 := Pi * large * large // and a float64 here
	fmt.Printf("%T %v | %T %v\n", a32, a32, a64, a64)

	fmt.Println("retries:", MaxRetries, "port:", DefaultPort)
	fmt.Printf("TimeoutSeconds is %T, DefaultPort is %T\n", TimeoutSeconds, DefaultPort)
	fmt.Println("states:", Pending, Running, Done)

	const big = 1 << 100 // fine as a constant, too big for any int
	fmt.Println("big >> 98 =", big>>98)
}
