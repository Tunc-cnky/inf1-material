package main

import "fmt"

func main() {
	// Fizzbuzz1()
	Fizzbuzz2()
	// Fizzbuzz3()
}

func Fizzbuzz3() {
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Print("FizzBuzz")
		case i%3 == 0:
			fmt.Print("Fizz")
		case i%5 == 0:
			fmt.Print("Buzz")
		default:
			fmt.Print(i)
		}
		fmt.Println()
	}

}

func Fizzbuzz2() {
	for i := 1; i <= 15; i++ {
		if i%3 == 0 {
			fmt.Print("Fizz")
		}
		if i%5 == 0 {
			fmt.Print("Buzz")
		}
		if i%5 != 0 && i%3 != 0 {
			// Wenn i % 15 == 0, dann muss i durch 3 und durch 5 teilbar sein
			fmt.Print(i)
		}
		fmt.Println()
	}
}

func Fizzbuzz1() {
	for i := 1; i <= 15; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("FizzBuzz")
		} else if i%3 == 0 {
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}
}
