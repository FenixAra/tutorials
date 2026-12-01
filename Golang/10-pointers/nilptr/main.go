package main

import "fmt"

type Config struct {
	Port int
}

func portOrDefault(c *Config) int {
	if c == nil {
		return 8080
	}
	return c.Port
}

func main() {
	var c *Config
	fmt.Println("c is nil:", c == nil)
	fmt.Println("port:", portOrDefault(c))
	fmt.Println("port:", portOrDefault(&Config{Port: 9000}))

	fmt.Println(c.Port) // panics
}
