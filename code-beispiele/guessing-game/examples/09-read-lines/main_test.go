package main

import (
	"bufio"
	"fmt"
	"strings"
)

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
	input := "0"

	guess, ok := checkInput(input, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// Ungültige Eingabe, die Zahl muss zwischen 1 und 100 liegen.
	// 0 false
}

func Example_checkInput_lowerBound() {
	// Example usage of the checkInput function
	input := "1"

	guess, ok := checkInput(input, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// 1 true
}

func Example_checkInput_upperBound() {
	// Example usage of the checkInput function
	input := "100"

	guess, ok := checkInput(input, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// 100 true
}

func Example_checkInput_tooHigh() {
	// Example usage of the checkInput function
	input := "101"

	guess, ok := checkInput(input, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// Ungültige Eingabe, die Zahl muss zwischen 1 und 100 liegen.
	// 0 false
}

func Example_checkInput_spaces() {
	// Spaces before and after the number are ignored
	input := "  42 "

	guess, ok := checkInput(input, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// 42 true
}

func Example_checkInput_notAnInteger() {
	// None of these inputs is a whole number:
	// letters, a number followed by letters, a decimal number,
	// an empty line, and two numbers on one line
	inputs := []string{"abc", "12abc", "3.7", "", "5 7"}

	for _, input := range inputs {
		guess, ok := checkInput(input, 1, 100)
		fmt.Println(guess, ok)
	}

	// Output:
	// Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// 0 false
	// Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// 0 false
	// Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// 0 false
	// Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// 0 false
	// Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// 0 false
}

func Example_getInput() {
	// The scanner reads from a string instead of the keyboard:
	// two invalid lines, then a valid one
	scanner := bufio.NewScanner(strings.NewReader("abc\n0\n42\n"))

	guess, ok := getInput(scanner, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// Rate eine Zahl zwischen 1 und 100: Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// Rate eine Zahl zwischen 1 und 100: Ungültige Eingabe, die Zahl muss zwischen 1 und 100 liegen.
	// Rate eine Zahl zwischen 1 und 100: 42 true
}

func Example_getInput_endOfInput() {
	// The input ends after an invalid line
	scanner := bufio.NewScanner(strings.NewReader("abc\n"))

	guess, ok := getInput(scanner, 1, 100)
	fmt.Println(guess, ok)

	// Output:
	// Rate eine Zahl zwischen 1 und 100: Ungültige Eingabe, bitte eine ganze Zahl eingeben.
	// Rate eine Zahl zwischen 1 und 100: 0 false
}
