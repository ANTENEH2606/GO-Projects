package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter first number: ")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)
	num1, err1 := strconv.ParseFloat(input1, 64)
	if err1 != nil {
		fmt.Println("Please enter valid numbers.")
		return
	}

	fmt.Print("Enter operator (+, -, *, /): ")
	operator, _ := reader.ReadString('\n')
	operator = strings.TrimSpace(operator)

	fmt.Print("Enter second number: ")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)
	num2, err2 := strconv.ParseFloat(input2, 64)
	if err2 != nil {
		fmt.Println("Please enter valid numbers.")
		return
	}

	result, err := calculate(operator, num1, num2)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Result: %.4f\n", result)
}

func calculate(operator string, number1, number2 float64) (float64, error) {
	switch operator {
	case "+":
		return number1 + number2, nil
	case "-":
		return number1 - number2, nil
	case "*":
		return number1 * number2, nil
	case "/":
		if number2 == 0 {
			return 0, fmt.Errorf("Error: Division by zero is not allowed.")
		}
		return number1 / number2, nil
	default:
		return 0, fmt.Errorf("Error: Invalid operator. Please use +, -, *, or /.")
	}
}
