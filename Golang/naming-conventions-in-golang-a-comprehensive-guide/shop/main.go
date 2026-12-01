// Command shop uses package store and its exported names.
package main

import (
	"errors"
	"fmt"

	"example.com/naming/store"
)

// total adds up anything that has a price.
func total(items ...store.Pricer) int64 {
	var sum int64
	for _, it := range items {
		sum += it.Price()
	}
	return sum
}

func main() {
	s := store.New()
	for _, name := range []string{" pen ", "notebook", "bag", "cap"} {
		id, err := s.Add(name, 2500)
		if err != nil {
			fmt.Println("add", name+":", err)
			continue
		}
		fmt.Println("added", id)
	}

	pen, _ := s.ByID(1)
	pen.SetPrice(1000)
	book, _ := s.ByID(2)
	fmt.Printf("%q costs %d, total %d paise\n", pen.Name, pen.Price(), total(pen, book))

	if _, err := s.ByID(9); errors.Is(err, store.ErrNotFound) {
		fmt.Println("id 9:", err)
	}
}
