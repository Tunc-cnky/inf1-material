package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	secret := rand.IntN(101) - 50
	secret = 0

	for range 3 {
		var input int // ist das selbe wie input := 0
		for {
			fmt.Print("Gib eine Zahl ein zwischen -50 und 50 ein: ")
			fmt.Scanln(&input)

			if input > 50 || input < -50 {
				fmt.Println("Das war keine zulässige Eingabe.")
			} else {
				break
			}
		}

		if input == secret {
			fmt.Println("Das war Richtig.")
			return
		} else {
			fmt.Println("Das war falsch")
		}
	}
	fmt.Printf("Die richtige Zahl ist %d.\n", secret)
}
