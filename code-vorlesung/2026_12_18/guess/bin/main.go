package main

import (
	"fmt"
	"inf1-material/code-vorlesung/2026_12_18/guess"
)

func main() {
	secret := guess.SelectRandomNumber()

	for range 3 {

		input := guess.GetPlayerInput()

		if guess.PlayerWins(input, secret) {
			return // Beendet das Spiel.
		}
	}
	fmt.Printf("Die richtige Zahl ist %d.\n", secret)
}
