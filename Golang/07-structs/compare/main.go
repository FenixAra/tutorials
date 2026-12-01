package main

import "fmt"

type point struct{ X, Y int }

func main() {
	a := point{1, 2}
	b := point{1, 2}
	fmt.Println("a == b:", a == b)

	// comparable structs work as map keys
	visits := map[point]int{}
	visits[a]++
	visits[b]++
	visits[point{5, 5}]++
	fmt.Println(visits)

	// anonymous struct: handy for one-off data, like test cases
	tests := []struct {
		in   int
		want string
	}{{1, "odd"}, {4, "even"}}
	for _, t := range tests {
		fmt.Printf("%+v\n", t)
	}
}
