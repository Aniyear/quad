package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	QuadType := ""
	for {
		fmt.Print("Enter Quads : ")
		scanner.Scan()
		QuadType = strings.ToUpper(scanner.Text())

		if QuadType == "A" || QuadType == "B" || QuadType == "C" || QuadType == "D" || QuadType == "E" {
			break
		}
		fmt.Println("Выбери то что есть! Подсказка это (A,B,C,D,E)")
	}
	x, y := 0, 0
	for {
		fmt.Print("Enter(x y): ")
		scanner.Scan()
		inputs := strings.Split(scanner.Text(), " ")
		if len(inputs) != 2 {
			fmt.Println("Only integers")
			continue
		}

		tempX, err1 := strconv.Atoi(inputs[0])
		tempY, err2 := strconv.Atoi(inputs[1])
		if err1 != nil || err2 != nil || tempX <= 0 || tempY <= 0 {
			fmt.Println("Only only two integers")
			continue
		}

		x, y = tempX, tempY
		break
	}
	switch QuadType {
	case "A":
		QuadA(x, y)
	case "B":
		QuadB(x, y)
	case "C":
		QuadC(x, y)
	case "D":
		QuadD(x, y)
	case "E":
		QuadE(x, y)
	}
}
