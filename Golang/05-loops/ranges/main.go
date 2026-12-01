package main

import (
	"fmt"
	"slices"
)

func main() {
	cities := []string{"Chennai", "Pune", "Kochi"}
	for i, city := range cities {
		fmt.Println(i, city)
	}

	for _, city := range cities {
		city = "changed" // only the copy changes
		_ = city
	}
	fmt.Println(cities)

	for i := range cities {
		cities[i] += "!"
	}
	fmt.Println(cities)

	for i, r := range "naïve" {
		fmt.Printf("byte %d: %c\n", i, r)
	}

	for i, city := range slices.Backward(cities) {
		fmt.Println("backward", i, city)
	}
}
