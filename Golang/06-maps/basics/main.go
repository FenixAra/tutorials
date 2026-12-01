package main

import "fmt"

func main() {
	stock := make(map[string]int)
	stock["apple"] = 50
	stock["mango"] = 20
	stock["apple"] = 45 // same key: update
	fmt.Println(stock, "len", len(stock))

	pincodes := map[string]string{
		"Chennai":   "600001",
		"Bengaluru": "560001",
	}
	fmt.Println(pincodes["Chennai"])

	delete(stock, "mango")
	delete(stock, "kiwi") // missing key: no error
	fmt.Println(stock, "len", len(stock))
}
