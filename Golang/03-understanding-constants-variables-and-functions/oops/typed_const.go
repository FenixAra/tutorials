//go:build ignore

package main

import "fmt"

const TimeoutSeconds int64 = 30

func main() {
	var wait int = TimeoutSeconds
	fmt.Println(wait)
}
