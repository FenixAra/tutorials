package main

import (
	"fmt"
	"strings"
)

type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Tags []string

func (t Tags) Has(tag string) bool {
	for _, x := range t {
		if strings.EqualFold(x, tag) {
			return true
		}
	}
	return false
}

func main() {
	temp := Celsius(31.5)
	fmt.Printf("%.1fC is %.1fF\n", temp, temp.Fahrenheit())

	t := Tags{"Golang", "Tutorial"}
	fmt.Println(t.Has("golang"), t.Has("docker"))

	// A method value: the receiver is bound.
	f := temp.Fahrenheit
	fmt.Println(f())
	// A method expression: the receiver becomes the first argument.
	g := Celsius.Fahrenheit
	fmt.Println(g(100))
}
