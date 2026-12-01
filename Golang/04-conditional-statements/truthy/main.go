//go:build ignore

// This file does not compile on purpose: Go has no truthy values.
// Run it with: go run truthy/main.go
package main

import "fmt"

func main() {
	count := 3
	if count {
		fmt.Println("we have items")
	}
}
