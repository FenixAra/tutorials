package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func depositByValue(a Account, amount int) {
	a.Balance += amount
}

func depositByPointer(a *Account, amount int) {
	a.Balance += amount // same as (*a).Balance
}

func main() {
	acc := Account{Owner: "aravind", Balance: 100}

	depositByValue(acc, 50)
	fmt.Println("after value:", acc.Balance)

	depositByPointer(&acc, 50)
	fmt.Println("after pointer:", acc.Balance)

	// Slices and maps already carry a pointer inside them.
	m := map[string]int{"a": 1}
	bump(m)
	fmt.Println("map after bump:", m["a"])
}

func bump(m map[string]int) {
	m["a"]++
}
