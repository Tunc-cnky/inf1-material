package quiz

import "fmt"

func Double(n int) {
	n = n * 2
}

func Double_v2(n int) int {
	n = n * 2
	return n
}

func ExampleDouble() {
	x := 3

	// Der Aufruf von Double hat keinen Effekt.
	Double(x)
	fmt.Println(x)

	// Eine Funktion, die den verdoppelten Wert mit return
	// zururückliefert, kann einen Effekt haben.
	x = Double_v2(x)
	fmt.Println(x)

	// Output:
}
