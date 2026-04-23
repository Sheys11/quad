package piscine

import "fmt"

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	topBottom := "A"
	for i := 1; i < x-1; i++ {
		topBottom += "B"
	}
	if x > 1 {
		topBottom += "A"
	}

	middle := "B"
	for i := 1; i < x-1; i++ {
		middle += " "
	}
	if x > 1 {
		middle += "B"
	}

	fmt.Println(topBottom)
	if y > 1 {
		for i := 1; i < y-1; i++ {
			fmt.Println(middle)
		}
		fmt.Println(topBottom)
	}
}