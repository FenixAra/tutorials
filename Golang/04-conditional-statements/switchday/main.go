package main

import (
	"fmt"
	"time"
)

func plan(day time.Weekday) string {
	switch day {
	case time.Saturday, time.Sunday:
		return "weekend, no alarm"
	case time.Friday:
		return "last working day"
	case time.Monday:
		return "standup at 10"
	default:
		return "normal working day"
	}
}

func main() {
	start := time.Date(2026, time.November, 27, 0, 0, 0, 0, time.UTC)
	for i := range 4 {
		d := start.AddDate(0, 0, i).Weekday()
		fmt.Printf("%-9s %s\n", d, plan(d))
	}

	switch level := 2; level {
	case 1:
		fmt.Println("level 1")
	case 2:
		fmt.Println("level 2")
		fallthrough
	case 3:
		fmt.Println("level 3 (reached by fallthrough)")
	case 4:
		fmt.Println("level 4")
	}
}
