# Todo List CLI in Go

This is a simple command-line Todo List application written in Go. It allows you to add, delete, and view tasks interactively from your terminal.

## Features

- Add new todo tasks
- Delete existing tasks by their index
- View the current list of todos
- Simple CLI menu for easy interaction

## Usage

1. Save the code to a file, for example `main.go`.

2. Open your terminal and navigate to the directory containing `main.go`.

3. Run the application using in terminal by writing `go run main.go`:

4. The program will show the current todo list and a menu with options:

Todo list:
(empty)

Options:
1. Add todo
2. Delete todo
3. Exit
Choose an option:

5. Input the option number and press Enter to interact:

- **1**: Prompts you to enter a new todo task.
- **2**: Prompts you to enter the index number of the todo to delete.
- **3**: Exits the program.

6. The todo list updates after each operation, showing the current tasks.

## Error Handling

- Adding an empty todo displays an error message: "Cannot add empty todo".
- Deleting with an invalid or out-of-range index results in: "Invalid index".
- Entering a non-integer for the delete option shows: "Invalid number".
- Choosing an invalid menu option displays: "Invalid option".

