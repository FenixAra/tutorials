// Command tidy is a small program in the shape gofmt leaves it.
package main

import "fmt"

// Point is a spot on a grid.
type Point struct {
	X     int    // across
	Y     int    // down
	Label string // shown in the output
}

// calculateSum returns the sum of a and b.
func calculateSum(a, b int) int {
	return a + b
}

// calculateAverage returns the mean of scores, or 0 for an empty slice.
func calculateAverage(scores []int) float64 {
	if len(scores) == 0 {
		return 0
	}
	sum := 0
	for _, score := range scores {
		sum += score
	}
	return float64(sum) / float64(len(scores))
}

// describeOrder has a long parameter list, so each parameter
// gets its own line, with a comma after the last one too.
func describeOrder(
	customer string,
	item string,
	quantity int,
	pricePaise int,
	express bool,
) string {
	total := quantity*pricePaise + 4000
	if express {
		total += 9900
	}
	return fmt.Sprintf("%s: %d x %s = Rs %d", customer, quantity, item, total/100)
}

// dayType says whether day falls on a weekend.
func dayType(day string) string {
	switch day {
	case "Saturday", "Sunday":
		return "weekend"
	default:
		return "weekday"
	}
}

func main() {
	p := Point{X: 1, Y: 2, Label: "home"}
	fmt.Println(p.Label, calculateSum(p.X, p.Y))
	fmt.Println(calculateAverage([]int{70, 85, 90}), calculateAverage(nil))

	age := 17
	if age >= 18 {
		fmt.Println("You can vote.")
	} else {
		fmt.Println("Not yet, wait", 18-age, "year")
	}

	x, y, z := 0, 7, 5
	if (x > 0 && y <= 10) ||
		(x == 0 && z == 5) {
		fmt.Println("long condition is true")
	}

	fmt.Println(dayType("Sunday"), dayType("Thursday"))
	fmt.Println(describeOrder("Priya", "keyboard", 2, 149900, true))
}
