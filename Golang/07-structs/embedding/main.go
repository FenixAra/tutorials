package main

import "fmt"

type Person struct {
	Name string
	City string
}

func (p Person) Greeting() string {
	return "Hi, I'm " + p.Name + " from " + p.City
}

type Employee struct {
	Person  // embedded: no field name, just the type
	Company string
	Role    string
}

func printPerson(p Person) {
	fmt.Println("person:", p.Name)
}

func main() {
	e := Employee{
		Person:  Person{Name: "Asha", City: "Kochi"},
		Company: "Acme",
		Role:    "SRE",
	}

	fmt.Println(e.Name, "=", e.Person.Name) // promoted field
	fmt.Println(e.Greeting())               // promoted method
	fmt.Printf("%+v\n", e)

	printPerson(e.Person) // pass the embedded Person explicitly
}
