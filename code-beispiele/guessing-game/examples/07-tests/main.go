package main

import (
	"fmt"
	"math/rand"
)

func main() {
	secret_number := rand.Intn(100) + 1
	max_attempts := 3

	run(secret_number, max_attempts)
}

func checkInput(guess, min_number, max_number int) bool {
	if guess < min_number || guess > max_number {
		fmt.Printf("Ungültige Eingabe, die Zahl muss zwischen %d und %d liegen.\n", min_number, max_number)
		return false
	}
	return true
}

func checkGuess(guess, secret_number int) int {
	if guess == secret_number {
		fmt.Println("Richtig geraten!")
		return 0
	}
	if guess < secret_number {
		fmt.Println("Die gesuchte Zahl ist größer.")
		return -1
	} else {
		fmt.Println("Die gesuchte Zahl ist kleiner.")
		return 1
	}
}

func getInput(min_number, max_number int) int {
	var guess int
	for {
		fmt.Printf("Rate eine Zahl zwischen %d und %d: ", min_number, max_number)
		fmt.Scan(&guess)

		if checkInput(guess, min_number, max_number) {
			return guess
		}
	}
}

func run(secret_number, max_attempts int) {
	for range max_attempts {
		guess := getInput(1, 100)
		if checkGuess(guess, secret_number) == 0 {
			return
		}
	}
	fmt.Printf("Game Over! Die gesuchte Zahl war %d.\n", secret_number)
}
