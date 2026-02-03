package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Usage: calc <number1> <operator> <number2>")
		return
	}
	num1Str := os.Args[1]
	operator := os.Args[2]
	num2Str := os.Args[3]

	num1, err := strconv.ParseFloat(num1Str, 64)
	if err != nil {
		fmt.Println("Invalid number1")
		return
	}
	num2, err := strconv.ParseFloat(num2Str, 64)

	if err != nil {
		fmt.Println("Invalid number 2")
		return
	}

	switch operator {
	case "+":
		fmt.Println(num1 + num2)
	case "-":
		fmt.Println(num1 - num2)
	case "*":
		fmt.Println(num1 * num2)
	case "/":
		fmt.Println(num1 / num2)
	default:
		fmt.Println("Invalid operator")
		return
	}
}
