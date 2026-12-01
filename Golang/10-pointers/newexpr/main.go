package main

import "fmt"

type Options struct {
	Timeout *int // nil means "use the default"
	Name    *string
}

func main() {
	p := new(int)
	fmt.Println(*p)

	// Go 1.26+: new accepts an expression.
	opts := Options{Timeout: new(30), Name: new("shorty")}
	fmt.Println(*opts.Timeout, *opts.Name)

	// The old way needed a helper or a temporary variable.
	t := 30
	old := Options{Timeout: &t}
	fmt.Println(*old.Timeout)
}
