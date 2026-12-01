// goinfo prints which Go built this program and where it is running.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go version:", runtime.Version())
	fmt.Println("OS/arch:   ", runtime.GOOS+"/"+runtime.GOARCH)
	fmt.Println("CPUs:      ", runtime.NumCPU())
}
