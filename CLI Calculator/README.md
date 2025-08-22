# Simple CLI Calculator in Go

This is a simple command-line calculator tool written in Go. It supports basic arithmetic operations: addition, subtraction, multiplication, and division. The program reads user input from the terminal, performs the calculation, and displays the result.

## Features

- Supports four operators: `+`, `-`, `*`, `/`
- Handles decimal (floating-point) numbers
- Validates user input and operator correctness
- Gracefully handles division by zero with an error message
- Simple command-line interaction using standard input/output

## Requirements

- Go installed on your system (version 1.16 or later recommended)
- Terminal or command prompt access

## How to Use

1. Save the Go code in a file named, for example, `calculator.go`.

2. Open your terminal and navigate to the directory where you saved `calculator.go`.

3. Run the program by writing `go run main.go` and then:-

4. Follow the interactive prompts:

- Enter the first number (can be integer or floating point).
- Enter an operator (`+`, `-`, `*`, or `/`).
- Enter the second number.

5. The program will then display the result of the calculation or an error message if input is invalid.

## Error Handling

- If the user enters a non-numeric value for numbers, the program will display:
        `Please enter valid numbers`
- If the user attempts division by zero, the program will display:
        `Error: Division by zero is not allowed`
- If the user enters an invalid operator (not one of `+`, `-`, `*`, `/`), the program will display:
        `Error: Invalid operator. Please use +, -, *, or /`