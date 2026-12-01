package main

import "fmt"

type user struct{ name string }

func main() {
	users := []user{{"asha"}, {"ravi"}, {"meena"}}

	var ptrs []*user
	for _, u := range users {
		ptrs = append(ptrs, &u) // pointer to the loop copy
	}
	ptrs[0].name = "changed"
	fmt.Println(users[0].name, ptrs[0].name, ptrs[2].name)

	var real []*user
	for i := range users {
		real = append(real, &users[i]) // pointer into the slice
	}
	real[0].name = "changed"
	fmt.Println(users[0].name)
}
