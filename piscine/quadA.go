package piscine

import "fmt"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	// Build top/bottom border row: o---o
	topBottom := "o"
	for i := 1; i < x-1; i++ {
		topBottom += "-"
	}
	if x > 1 {
		topBottom += "o"
	}

	// Build middle row: |   |
	middle := "|"
	for i := 1; i < x-1; i++ {
		middle += " "
	}
	if x > 1 {
		middle += "|"
	}

	// Print top row
	fmt.Println(topBottom)

	// Print middle rows (only if height > 1)
	if y > 1 {
		for i := 1; i < y-1; i++ {
			fmt.Println(middle)
		}
		// Print bottom row
		fmt.Println(topBottom)
	}
}
