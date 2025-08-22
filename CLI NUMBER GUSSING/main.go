package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	secretNumber := rand.Intn(100) + 1 // Random number between 1-100
	attempts := 0

	for {
		var guess int
		fmt.Print("Enter your guess (1-100): ")
		_, err := fmt.Scan(&guess)
		if err != nil {
			fmt.Println("Please enter a valid number")
			continue
		}

		attempts++

		if guess == secretNumber {
			fmt.Printf("Correct! You guessed it in %d attempts!\n", attempts)
			break
		} else if guess < secretNumber {
			fmt.Println("Too low! Try again.")
		} else {
			fmt.Println("Too high! Try again.")
		}
	}
}
