package main

import (
	"errors"
	"fmt"
)

const Pi = 3.14159

func circleArea(radius float64) float64 {
	return Pi * radius * radius
}

// balance is a copy, so the caller must use the return value.
func updateBalance(balance, amount float64) float64 {
	balance += amount
	return balance
}

func greetUser(name string) string {
	if name == "" {
		return "Welcome!"
	}
	return "Hello, " + name + "!"
}

func totalCost(price float64, quantity int) float64 {
	subtotal := price * float64(quantity)
	discount := subtotal * 0.10
	return subtotal - discount
}

// Two return values: the result and an error.
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	fmt.Printf("area: %.2f\n", circleArea(2))

	balance := 1000.0
	updateBalance(balance, 500)
	fmt.Println("balance after ignoring result:", balance)
	balance = updateBalance(balance, 500)
	fmt.Println("balance after assigning:", balance)

	fmt.Println(greetUser("Priya"))
	fmt.Println(greetUser(""))

	fmt.Printf("total: %.2f\n", totalCost(250, 3))

	if q, err := divide(10, 3); err == nil {
		fmt.Println("10 / 3 =", q)
	}
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}
}
