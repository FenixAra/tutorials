package main

import "fmt"

func main() {
	isWeekend := true
	if isWeekend {
		fmt.Println("Enjoy your weekend!")
	}

	age := 17
	if age >= 18 {
		fmt.Println("You can apply for a driving licence.")
	} else {
		fmt.Println("Not yet, wait", 18-age, "more year(s).")
	}

	marks := 72
	if marks >= 90 {
		fmt.Println("Grade A")
	} else if marks >= 75 {
		fmt.Println("Grade B")
	} else if marks >= 60 {
		fmt.Println("Grade C")
	} else {
		fmt.Println("Grade D")
	}
}
