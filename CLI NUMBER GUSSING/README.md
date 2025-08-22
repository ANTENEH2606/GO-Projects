# Number Guessing Game in Go

This is a simple command-line number guessing game written in the Go programming language.

## Description

The program generates a random secret number between 1 and 100. The player tries to guess the number by entering their guesses in the terminal. After each guess, the program provides feedback whether the guess was too low, too high, or correct. The game continues until the player guesses the correct number, with the total number of attempts displayed.

## Features

- Generates a random secret number between 1 and 100.
- User inputs guesses via the terminal.
- Provides feedback on each guess (too low, too high, correct).
- Counts and displays the number of attempts taken to guess correctly.


## How to Run

1. Save the code in a file named `main.go`.
2. Open a terminal and navigate to the directory containing `main.go`.
3. write `go run main.go` in terminal
4. Follow the prompt by entering your guesses. The program will guide you by telling you if your guess is too high or too low.
5. When you guess the secret number correctly, the program will congratulate you and display the number of attempts you made.

## Error Handling

- If the user enters invalid input (e.g., non-numeric), the program prompts them to enter a valid number without crashing.


