package main

import "fmt"

func isCitizen(name string) bool {
	fmt.Println("  (checking citizenship for", name+")")
	return true
}

func main() {
	people := []struct {
		name string
		age  int
	}{{"Asha", 34}, {"Ravi", 16}}

	for _, p := range people {
		if p.age >= 18 && isCitizen(p.name) {
			fmt.Println(p.name, "can vote")
		} else {
			fmt.Println(p.name, "can't vote yet")
		}
	}

	isHoliday, isSunday := false, true
	if isHoliday || isSunday {
		fmt.Println("office closed")
	}
	if !isHoliday {
		fmt.Println("not a holiday")
	}
}
