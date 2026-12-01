package main

import (
	"fmt"
	"maps"
	"slices"
)

type order struct {
	City   string
	Amount int
}

func main() {
	orders := []order{
		{"Chennai", 450}, {"Pune", 1200}, {"Chennai", 300},
		{"Kochi", 800}, {"Pune", 150}, {"Chennai", 999},
	}

	total := map[string]int{}
	byCity := map[string][]int{}
	for _, o := range orders {
		total[o.City] += o.Amount
		byCity[o.City] = append(byCity[o.City], o.Amount)
	}

	for _, city := range slices.Sorted(maps.Keys(total)) {
		fmt.Printf("%-8s Rs %4d from %d orders %v\n", city, total[city], len(byCity[city]), byCity[city])
	}
}
