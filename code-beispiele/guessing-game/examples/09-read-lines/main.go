package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

const (
	settings_file        = "settings.txt"
	default_max_attempts = 3
	default_min_number   = 1
	default_max_number   = 100
)

func main() {
	max_attempts, min_number, max_number := readSettings()
	secret_number := rand.Intn(max_number-min_number+1) + min_number
	run(secret_number, max_attempts, min_number, max_number)
}

func readSettings() (int, int, int) {
	file, err := os.Open(settings_file)
	if err != nil {
		return default_max_attempts, default_min_number, default_max_number
	}
	defer file.Close()

	var max_attempts, min_number, max_number int
	_, err = fmt.Fscan(file, &max_attempts, &min_number, &max_number)
	if err != nil || max_attempts < 1 || min_number > max_number || max_number-min_number+1 <= 0 {
		return default_max_attempts, default_min_number, default_max_number
	}

	return max_attempts, min_number, max_number
}

func checkInput(input string, min_number, max_number int) (int, bool) {
	guess, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		fmt.Println("Ungültige Eingabe, bitte eine ganze Zahl eingeben.")
		return 0, false
	}
	if guess < min_number || guess > max_number {
		fmt.Printf("Ungültige Eingabe, die Zahl muss zwischen %d und %d liegen.\n", min_number, max_number)
		return 0, false
	}
	return guess, true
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

func getInput(scanner *bufio.Scanner, min_number, max_number int) (int, bool) {
	for {
		fmt.Printf("Rate eine Zahl zwischen %d und %d: ", min_number, max_number)
		if !scanner.Scan() {
			return 0, false
		}

		guess, ok := checkInput(scanner.Text(), min_number, max_number)
		if ok {
			return guess, true
		}
	}
}

func run(secret_number, max_attempts, min_number, max_number int) {
	scanner := bufio.NewScanner(os.Stdin)
	for range max_attempts {
		guess, ok := getInput(scanner, min_number, max_number)
		if !ok {
			fmt.Printf("\nSpiel abgebrochen. Die gesuchte Zahl war %d.\n", secret_number)
			return
		}

		if checkGuess(guess, secret_number) == 0 {
			return
		}
	}
	fmt.Printf("Game Over! Die gesuchte Zahl war %d.\n", secret_number)
}
