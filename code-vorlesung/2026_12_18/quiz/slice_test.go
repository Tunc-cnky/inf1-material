package quiz

import "fmt"

func Example_append() {

	primes := []int{2, 3, 5}
	numbers := primes

	fmt.Println(primes)
	fmt.Println(numbers)

	numbers = append(numbers, 0)

	fmt.Println(primes)
	fmt.Println(numbers)

	// Output:
}

func Example_subslices() {
	primes := []int{2, 3, 5, 7, 11, 13, 17, 19}
	smallPrimes := primes[:4]

	fmt.Println(primes)
	fmt.Println(smallPrimes)

	smallPrimes[3] = 97

	fmt.Println(primes)
	fmt.Println(smallPrimes)

	smallPrimes = append(smallPrimes, 59)

	fmt.Println(primes)
	fmt.Println(smallPrimes)

	primes = append(primes, 37)
	smallPrimes = append(smallPrimes, 23)

	fmt.Println(primes)
	fmt.Println(smallPrimes)

	// Output:
}

func Example_make() {
	l1 := []int{2, 3, 5, 7, 11}
	l2 := make([]int, 5, 10)
	l2[3] = 42
	fmt.Println(len(l2))

	fmt.Println(l1)
	fmt.Println(l2)

	// Output:
}

func Example_pointers() {
	x := 3
	Double_v3(&x)
	fmt.Println(x)

	// Output:
}

func Double_v3(n *int) {
	fmt.Println(n)
	*n = *n * 2
}
