//go:build go1.21

// Same code as ./closures, but this build line makes the file use
// Go 1.21 language rules, where one i was shared by every pass.
package main

import "fmt"

func main() {
	var printers []func()
	for i := 0; i < 3; i++ {
		printers = append(printers, func() { fmt.Println("i =", i) })
	}
	for _, p := range printers {
		p()
	}
}
