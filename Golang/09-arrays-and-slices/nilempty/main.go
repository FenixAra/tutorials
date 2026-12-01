package main

import (
	"encoding/json"
	"fmt"
)

type resp struct {
	Links []string `json:"links"`
}

func main() {
	var a []string
	b := []string{}
	fmt.Println(a == nil, b == nil, len(a), len(b))

	ja, _ := json.Marshal(resp{Links: a})
	jb, _ := json.Marshal(resp{Links: b})
	fmt.Println(string(ja))
	fmt.Println(string(jb))

	a = append(a, "works on nil too")
	fmt.Println(a)

	grid := make([][]int, 3)
	for i := range grid {
		grid[i] = make([]int, 4)
	}
	grid[1][2] = 7
	for _, row := range grid {
		fmt.Println(row)
	}
}
