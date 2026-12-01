//go:build ignore

package main

import "fmt"

const MaxRetries = 10

func main() {
	MaxRetries = 20
	fmt.Println(MaxRetries)
}
