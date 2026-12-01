package main

import (
	"fmt"
	"maps"
)

func addBonus(scores map[string]int) {
	for k := range scores {
		scores[k] += 5
	}
}

func main() {
	scores := map[string]int{"Anu": 80, "Bala": 70}
	addBonus(scores)
	fmt.Println("after addBonus:", scores)

	alias := scores
	alias["Anu"] = 0
	fmt.Println("after alias change:", scores)

	backup := maps.Clone(scores)
	backup["Bala"] = 100
	fmt.Println("scores:", scores, "backup:", backup)
	fmt.Println("equal?", maps.Equal(scores, backup))
}
