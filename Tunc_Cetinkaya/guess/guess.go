package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// secret := rand.IntN(101) - 50
	//secret = 0

	secret := SelectRandomNumber()

	for range 3 {

		input := GetPlayerInput()

		if CheckPlayerWins(input, secret) {
			return
		}
	}
	fmt.Printf("Die richtige Zahl ist %d.\n", secret)
}

// SelectRandomNumber erwürfelt eine Zahl zwischen -50 und 50
func SelectRandomNumber() int {
	return rand.IntN(101) - 50

}

// GGetPlayerInput fragt den spieler nach seiner Zahl-
func GetPlayerInput() int {

	var input int // ist das selbe wie input := 0
	for {
		fmt.Print("Gib eine Zahl ein zwischen -50 und 50 ein: ")
		fmt.Scanln(&input)

		if input > 50 || input < -50 {
			fmt.Println("Das war keine zulässige Eingabe.")
		} else {
			return input
		}
	}
}

// CheckPlayerWins prüft ob der spieler geownnen hat
// Gibt an wenn der spieler gewinnt oder nicht
func CheckPlayerWins(input, secret int) bool {

	if input == secret {
		fmt.Println("Das war Richtig.")
		return true
	} else {
		fmt.Println("Das war falsch")
		return false
	}
}
