package main

import (
	"fmt"

	"example.com/clicks"
)

func main() {
	c := clicks.New()
	for _, code := range []string{"go", "k9", "go", "go"} {
		fmt.Println(code, c.Hit(code))
	}
}
