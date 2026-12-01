package main

import "fmt"

type Person struct {
	Name string
	Age  int
	City string
}

func main() {
	a := Person{"Priya", 29, "Chennai"} // positional: every field, in order
	b := Person{Name: "Arjun", City: "Pune"}
	var c Person // every field gets its zero value

	fmt.Println(a)
	fmt.Printf("%+v\n", b)
	fmt.Printf("%+v\n", c)
	fmt.Printf("%q %d\n", c.Name, c.Age)

	b.Age = 34
	fmt.Println(b.Name, "is", b.Age)
}
