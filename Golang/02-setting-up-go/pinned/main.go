// pinned is its own module; its go.mod asks for the go1.27.4 toolchain.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("built with", runtime.Version())
}
