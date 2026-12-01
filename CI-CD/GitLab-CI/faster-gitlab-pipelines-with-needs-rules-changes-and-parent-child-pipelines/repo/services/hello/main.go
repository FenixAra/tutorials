// hello is a toy second service, only here so the monorepo has something to skip.
package main

import "fmt"

func main() { fmt.Println(Greeting()) }

// Greeting returns the text main prints.
func Greeting() string { return "hello from the monorepo" }
