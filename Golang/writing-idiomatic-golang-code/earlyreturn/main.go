// Command earlyreturn shows the same check written nested and with early returns.
package main

import (
	"errors"
	"fmt"
)

type order struct {
	ID    int
	Qty   int
	Email string
}

func checkNested(o order) error {
	if o.Qty > 0 {
		if o.Email != "" {
			if o.Qty <= 10 {
				return nil
			} else {
				return errors.New("max 10 per order")
			}
		} else {
			return errors.New("email is required")
		}
	} else {
		return errors.New("qty must be positive")
	}
}

func check(o order) error {
	if o.Qty <= 0 {
		return errors.New("qty must be positive")
	}
	if o.Email == "" {
		return errors.New("email is required")
	}
	if o.Qty > 10 {
		return errors.New("max 10 per order")
	}
	return nil
}

func main() {
	orders := []order{{1, 2, "a@example.com"}, {2, 0, "b@example.com"}, {3, 4, ""}, {4, 50, "d@example.com"}}
	for _, o := range orders {
		fmt.Printf("order %d: nested=%v early=%v\n", o.ID, checkNested(o), check(o))
	}
}
