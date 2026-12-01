package main

import "fmt"

func main() {
	stock := map[string]int{"apple": 45, "grapes": 0}

	fmt.Println("kiwi:", stock["kiwi"])     // missing key gives the zero value
	fmt.Println("grapes:", stock["grapes"]) // stored zero looks the same

	for _, fruit := range []string{"grapes", "kiwi"} {
		if n, ok := stock[fruit]; ok {
			fmt.Println(fruit, "is stocked, count", n)
		} else {
			fmt.Println(fruit, "is not in the map at all")
		}
	}
}
