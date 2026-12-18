package listen

import "fmt"

func ExampleWoerterGross() {
	s1 := "hallo welt"
	s2 := WoerterGross(s1)
	fmt.Println(s2)

	s3 := "anderer string"
	s4 := WoerterGross(s3)
	fmt.Println(s4)

	// Output:
	// Hallo Welt
	// Anderer String
}

func ExampleWoerterGross_special() {
	s1 := "hallo Welt"
	s2 := WoerterGross(s1)
	fmt.Println(s2)

	s3 := "!anderer string"
	s4 := WoerterGross(s3)
	fmt.Println(s4)

	// Output:
	// Hallo Welt
	// !anderer String
}
