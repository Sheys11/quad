package piscine

import "fmt"

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	top := "/"
	for i := 1; i < x-1; i++ {
		top += "*"
	}
	if x > 1 {
		top += "\\"
	}

	bottom := "\\"
	for i := 1; i < x-1; i++ {
		bottom += "*"
	}
	if x > 1 {
		bottom += "/"
	}

	middle := "*"
	for i := 1; i < x-1; i++ {
		middle += " "
	}
	if x > 1 {
		middle += "*"
	}

	fmt.Println(top)
	if y > 1 {
		for i := 1; i < y-1; i++ {
			fmt.Println(middle)
		}
		fmt.Println(bottom)
	}
}
