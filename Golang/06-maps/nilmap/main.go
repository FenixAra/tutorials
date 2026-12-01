package main

import "fmt"

func main() {
	var prices map[string]int // declared, never made: nil
	fmt.Println(prices == nil, len(prices), prices["tea"])

	prices["tea"] = 15 // panics: assignment to entry in nil map
	fmt.Println("never printed")
}
