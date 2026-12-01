package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	marks := map[string]int{"Anu": 81, "Bala": 67, "Chitra": 92, "Dev": 74, "Esha": 88}

	for range 3 {
		for name := range marks {
			fmt.Print(name, " ")
		}
		fmt.Println()
	}

	for _, name := range slices.Sorted(maps.Keys(marks)) {
		fmt.Printf("%-7s %d\n", name, marks[name])
	}
}
