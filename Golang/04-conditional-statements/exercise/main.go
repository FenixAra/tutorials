package main

import "fmt"

// ticketPrice returns the price of a movie ticket in rupees.
// Base price 200, morning shows (before 12) are 150,
// children under 12 and seniors 60+ pay half.
func ticketPrice(age, hour int) int {
	price := 200
	if hour < 12 {
		price = 150
	}
	if age < 12 || age >= 60 {
		price /= 2
	}
	return price
}

func main() {
	cases := []struct{ age, hour int }{{30, 18}, {30, 10}, {8, 18}, {65, 10}}
	for _, c := range cases {
		fmt.Printf("age %2d, %2d:00 show -> Rs %d\n", c.age, c.hour, ticketPrice(c.age, c.hour))
	}
}
