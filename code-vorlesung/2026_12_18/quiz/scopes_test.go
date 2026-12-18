package quiz

import "fmt"

func ExampleScopes() {
	Scopes()

	// Output:
}

func Scopes() { // Scope 0
	x := 1 // x_0
	{      // Scope 1
		x := 2 // x_1
		{      // Scope 2
			x = 3 // immer noch x_1
			fmt.Println(x)
		}
		fmt.Println(x)
	}
	fmt.Println(x)
}
