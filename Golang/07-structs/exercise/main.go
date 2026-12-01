package main

import "fmt"

type Item struct {
	Name  string
	Price int // rupees
	Qty   int
}

type Order struct {
	ID       int
	Customer string
	Items    []Item
}

func total(o Order) int {
	sum := 0
	for _, it := range o.Items {
		sum += it.Price * it.Qty
	}
	return sum
}

func main() {
	o := Order{
		ID:       1001,
		Customer: "Karthik",
		Items: []Item{
			{Name: "Filter coffee", Price: 40, Qty: 2},
			{Name: "Masala dosa", Price: 90, Qty: 1},
		},
	}
	o.Items = append(o.Items, Item{Name: "Vada", Price: 30, Qty: 2})
	fmt.Printf("order %d for %s: %d items, Rs %d\n", o.ID, o.Customer, len(o.Items), total(o))
}
