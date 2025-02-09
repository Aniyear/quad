package main

import (
	"fmt"
	"os"
	"strconv"
)

func QuadMain(x, y int, symbols []string) {
	if x <= 0 || y <= 0 || x > 300 || y > 300 {
		fmt.Println("Выведите правильные значения, max: 300, min: 1")
		return
	}

	i := 0 // height
	j := 0 // width

	for {
		if i == 0 {
			if j == 0 {
				fmt.Print(symbols[leftUp])
			} else if j == x-1 {
				fmt.Print(symbols[rightUp])
			} else {
				fmt.Print(symbols[horizontal])
			}
		} else if i == y-1 {
			if j == 0 {
				fmt.Print(symbols[leftDown])
			} else if j == x-1 {
				fmt.Print(symbols[rightDown])
			} else {
				fmt.Print(symbols[horizontal])
			}
		} else {
			if j == 0 || j == x-1 {
				fmt.Print(symbols[vertical])
			} else {
				fmt.Print(" ")
			}
		}

		if j == x-1 {
			fmt.Print("\n")
			j = 0
			i++
		} else {
			j++
		}

		if i == y {
			break
		}
	}
}

func QuadB(x, y int) {
	symbols := []string{"/", "\\", "\\", "/", "*", "*"}
	QuadMain(x, y, symbols)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: quadA <width> <height>")
		return
	}
	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])
	QuadB(x, y)
}

const (
	leftUp     = 0
	rightUp    = 1
	leftDown   = 2
	rightDown  = 3
	horizontal = 4
	vertical   = 5
)
