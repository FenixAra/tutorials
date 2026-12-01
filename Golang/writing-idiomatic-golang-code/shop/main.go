// Command shop parses a few prices and prints a cart total.
package main

import (
	"errors"
	"fmt"
	"os"

	"example.com/idiomatic/price"
)

func main() {
	lines := [][2]string{{"pen", "10"}, {"notebook", "Rs 45.50"}, {"bag", "12.345"}, {"cap", ""}}
	var cart []price.Item
	for _, line := range lines {
		p, err := price.Parse(line[1])
		if errors.Is(err, price.ErrEmpty) {
			fmt.Println("skip", line[0]+": no price")
			continue
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "skip", line[0]+":", err)
			continue
		}
		cart = append(cart, price.Item{Name: line[0], Paise: p, Qty: 2})
	}
	fmt.Println(len(cart), "items, total", price.Format(price.Total(cart)))
}
