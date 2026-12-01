package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func birthdayCopy(p Person) {
	p.Age++
}

func birthday(p *Person) {
	p.Age++ // same as (*p).Age++
}

func main() {
	priya := Person{Name: "Priya", Age: 29}

	twin := priya // a full copy
	twin.Name = "Twin"
	fmt.Println(priya.Name, twin.Name)

	birthdayCopy(priya)
	fmt.Println("after birthdayCopy:", priya.Age)

	birthday(&priya)
	fmt.Println("after birthday:", priya.Age)

	p := &priya
	(*p).Name = "Priya S"
	p.Age = 31
	fmt.Printf("%+v\n", priya)
}
