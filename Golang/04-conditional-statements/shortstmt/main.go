package main

import (
	"fmt"
	"strconv"
)

func main() {
	inputs := []string{"42", "4x2", "-7"}
	for _, in := range inputs {
		if n, err := strconv.Atoi(in); err != nil {
			fmt.Println("bad input:", err)
		} else if n < 0 {
			fmt.Println(n, "is negative")
		} else {
			fmt.Println(n, "doubled is", n*2)
		}
		// n and err don't exist here any more
	}
}
