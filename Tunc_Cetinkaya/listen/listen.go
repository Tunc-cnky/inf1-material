package listen

import (
	"fmt"
)

func Strings() {
	// Den Gesamten String ausgeben
	s := "Hallo Welt"
	// Nur den 2. Buchstaben ausgeben
	// Daher den Buchstaben an Stelle 1
	fmt.Println(s[1])
	// Der Buchstae "a" wurde als Ascii-Code ausgegeben
	// Jetzt als Buchstabe
	//fmt.Println(string(s[1]))
	fmt.Printf("%c\n", s[1])

	// Etwas an den String anhängen :

	s += "!"

	fmt.Println(s)

	// Einen Teilstring von s verwenden :
	fmt.Println(s[6:10])
}

func Listen() {
	l1 := []int{23, 42, 25, 16, -4, 62}
	var l2 []int

	fmt.Println(l1)
	fmt.Println(l2)

	// EIn einzlnen Element ausgeben:
	fmt.Println(l1[3])

	// ei einzelnen element verändern
	l1[3] = 999
	fmt.Println(l1)
	fmt.Println(l1[3])
	//etwas an die lste anhängen
	l1 = append(l1, 555)
	fmt.Println(l1)

	//element zu l2 hinzufügen
	l2 = append(l2, 15, 4, 6, 8)
	fmt.Println(l1)

	// Eine ganze lsite (l2) zu l1 hinzufügen
	l1 = append(l1, l2...)
	fmt.Println(l1)

	//subslices von Listen bilden
	fmt.Println(l1[3:8])
}
