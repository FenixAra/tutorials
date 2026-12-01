package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < 1 || n > 65535 {
		return 0, errors.New("port out of range")
	}
	return n, nil
}

func main() {
	for _, in := range []string{"8080", "http", "70000"} {
		port, err := parsePort(in)
		if err != nil {
			fmt.Printf("%q: %v\n", in, err)
			continue
		}
		fmt.Printf("%q: port %d\n", in, port)
	}

	_, err := os.ReadFile("does-not-exist.txt")
	fmt.Println(err)
}
