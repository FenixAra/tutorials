//go:build ignore

// Does not compile on purpose: an Employee is not a Person.
// Run it with: go run notaperson/main.go
package main

import "fmt"

type Person struct{ Name string }

type Employee struct {
	Person
	Role string
}

func printPerson(p Person) { fmt.Println(p.Name) }

func main() {
	e := Employee{Person: Person{Name: "Asha"}, Role: "SRE"}
	printPerson(e)
}
