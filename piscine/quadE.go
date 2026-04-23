package piscine

import "fmt"

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	top := "A"
	for i := 1; i < x-1; i++ {
		top += "B"
	}
	if x > 1 {
		top += "C"
	}

	bottom := "C"
	for i := 1; i < x-1; i++ {
		bottom += "B"
	}
	if x > 1 {
		bottom += "A"
	}

	middle := "B"
	for i := 1; i < x-1; i++ {
		middle += " "
	}
	if x > 1 {
		middle += "B"
	}

	fmt.Println(top)
	if y > 1 {
		for i := 1; i < y-1; i++ {
			fmt.Println(middle)
		}
		fmt.Println(bottom)
	}
}