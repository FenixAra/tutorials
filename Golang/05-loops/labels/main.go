package main

import "fmt"

func main() {
	grid := [][]int{
		{1, 3, 5},
		{7, -2, 9},
		{4, 6, 8},
	}

search:
	for r, row := range grid {
		for c, v := range row {
			if v < 0 {
				fmt.Printf("negative %d at row %d, col %d\n", v, r, c)
				break search
			}
			fmt.Println("checked", v)
		}
	}
	fmt.Println("done")
}
