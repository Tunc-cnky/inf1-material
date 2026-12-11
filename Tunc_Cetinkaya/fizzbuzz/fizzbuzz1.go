package main

import "fmt"

func main() {
	FizzBuzz1()
	//FizzBuzz2()
	//FizzBuzz3()
}

func FizzBuzz3() {
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Print("FizzBuzz")
		case i%3 == 0:
			fmt.Print("fizz")
		case i%5 == 0:
			fmt.Print("buzz")
		default:
			fmt.Print(i)
		}
		fmt.Println()
	}
}

func FizzBuzz2() {
	for i := 1; i <= 15; i++ {
		if i%3 == 0 {
			fmt.Println("Fizz")
		}
		if i%5 == 0 {
			fmt.Println("buzz")
		}
		if i%3 != 0 && i%5 != 0 { // oder i%15 != 0
			fmt.Print(i)
		}
		fmt.Println()
	}
}

func FizzBuzz1() {
	for i := 1; i <= 15; i++ { // for i := range 10   / i + 1 = i++

		// switch <-- googeln wichtiger befehl

		if i%3 == 0 && i%5 == 0 { // % ist zum überprüfen ob da ein rest ist oder nicht
			fmt.Println("FizzBuzz")
		} else if i%3 == 0 { // i/3 == 0 dann bleibt kein rest übrig
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}

}
