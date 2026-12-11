package listen

import (
	"fmt"
)

func Strings() {
	// Den gesamten String ausgeben
	s := "Hallo Welt"
	fmt.Println(s)

	// Nur den 2. Buchstaben ausgeben
	// D.h. den Buchstaben an Stelle 1
	fmt.Println(s[1])

	// Der Buchstabe 'a' wurde eben als
	// sein Ascii-Code ausgegeben.
	// Jetzt als Buchstabe:
	fmt.Printf("%c\n", s[1])

	// Etwas an den String anhängen:
	s += "!"
	fmt.Println(s)

	// Einen Teilstring von s verwenden:
	fmt.Println(s[6:10])
}

func Listen() {
	// Zwei Listen von Integern definieren.
	l1 := []int{23, 42, 15, 75, 123, -4}
	var l2 []int

	fmt.Println(l1)
	fmt.Println(l2)

	// Ein einzelnes Element ausgeben:
	fmt.Println(l1[3])

	// Ein einzelnes Element verändern:
	l1[3] = 999
	fmt.Println(l1)
	fmt.Println(l1[3])

	// Etwas an die Liste anhängen:
	l1 = append(l1, 555)
	fmt.Println(l1)

	// Elemente zu l2 hinzufügen:
	l2 = append(l2, 15, 4, 32, 25)
	fmt.Println(l2)

	// Eine ganze Liste (l2) zu l1 hinzufügen:
	l1 = append(l1, l2...)
	fmt.Println(l1)

	// Subslices von Listen bilden:
	fmt.Println(l1[3:8])
}
