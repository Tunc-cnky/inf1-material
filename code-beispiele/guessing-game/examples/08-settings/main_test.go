package main

import "fmt"

func Example_checkGuess_ok() {
	// Example usage of the CheckGuess function
	secret_number := 42
	guess := 42

	result := checkGuess(guess, secret_number)
	fmt.Println(result)

	// Output:
	// Richtig geraten!
	// 0
}

func Example_checkGuess_tooLow() {
	// Example usage of the CheckGuess function
	secret_number := 42
	guess := 30

	result := checkGuess(guess, secret_number)
	fmt.Println(result)

	// Output:
	// Die gesuchte Zahl ist größer.
	// -1
}

func Example_checkGuess_tooHigh() {
	// Example usage of the CheckGuess function
	secret_number := 42
	guess := 50

	result := checkGuess(guess, secret_number)
	fmt.Println(result)

	// Output:
	// Die gesuchte Zahl ist kleiner.
	// 1
}

func Example_checkInput_tooLow() {
	// Example usage of the checkInput function
	guess := 0

	result := checkInput(guess, 1, 100)
	fmt.Println(result)

	// Output:
	// Ungültige Eingabe, die Zahl muss zwischen 1 und 100 liegen.
	// false
}

func Example_checkInput_lowerBound() {
	// Example usage of the checkInput function
	guess := 1

	result := checkInput(guess, 1, 100)
	fmt.Println(result)

	// Output:
	// true
}

func Example_checkInput_upperBound() {
	// Example usage of the checkInput function
	guess := 100

	result := checkInput(guess, 1, 100)
	fmt.Println(result)

	// Output:
	// true
}

func Example_checkInput_tooHigh() {
	// Example usage of the checkInput function
	guess := 101

	result := checkInput(guess, 1, 100)
	fmt.Println(result)

	// Output:
	// Ungültige Eingabe, die Zahl muss zwischen 1 und 100 liegen.
	// false
}
