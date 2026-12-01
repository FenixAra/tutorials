// version prints the Go toolchain that compiled it.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("built with", runtime.Version())
}
