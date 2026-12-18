package guess

import (
	"fmt"
	"math/rand/v2"
)

// SelectRandomNumber erwürfelt eine Zahl zwischen -50 und 50.
func SelectRandomNumber() int {
	return rand.IntN(101) - 50
}

// GetPlayerInput fragt den Spieler nach seiner Zahl.
//
// Prüft, ob die eingegebene zulässig war (Bereich -50 bis 50)
// und wiederholt so lange, bis das erfüllt ist.
func GetPlayerInput() int {
	var input int
	for {
		fmt.Print("Gib eine Zahl zwischen -50 und 50 ein: ")
		fmt.Scanln(&input)

		if input > 50 || input < -50 {
			fmt.Println("Das war keine zulässige Eingabe.")
		} else {
			return input
		}
	}
}

// PlayerWins prüft, ob der Spieler gewonnen hat.
//
// Gibt auch sofort einen passenden String auf der Konsole aus.
func PlayerWins(input, secret int) bool {
	if input == secret {
		fmt.Println("Das war richtig.")
		return true
	} else {
		fmt.Println("Das war falsch.")
		return false
	}
}
