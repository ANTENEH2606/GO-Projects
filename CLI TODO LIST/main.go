package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var todos []string

func addTodo(task string) {
	task = strings.TrimSpace(task)
	if task != "" {
		todos = append(todos, task)
		fmt.Println("Added todo:", task)
	} else {
		fmt.Println("Cannot add empty todo")
	}
}

func deleteTodo(index int) {
	if index < 0 || index >= len(todos) {
		fmt.Println("Invalid index")
		return
	}
	todos = append(todos[:index], todos[index+1:]...)
	fmt.Println("Deleted todo at index", index)
}

func renderTodos() {
	fmt.Println("\nTodo list:")
	if len(todos) == 0 {
		fmt.Println("  (empty)")
		return
	}
	for i, todo := range todos {
		fmt.Printf("  %d: %s\n", i, todo)
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		renderTodos()
		fmt.Println("\nOptions:")
		fmt.Println(" 1. Add todo")
		fmt.Println(" 2. Delete todo")
		fmt.Println(" 3. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter new todo: ")
			if !scanner.Scan() {
				break
			}
			addTodo(scanner.Text())
		case "2":
			fmt.Print("Enter index to delete: ")
			if !scanner.Scan() {
				break
			}
			iStr := strings.TrimSpace(scanner.Text())
			i, err := strconv.Atoi(iStr)
			if err != nil {
				fmt.Println("Invalid number")
				continue
			}
			deleteTodo(i)
		case "3":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
