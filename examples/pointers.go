package main

import "fmt"

// Assigns zero to the integer passed
func setValueToZero(i int) {
	i = 0
}

// Assigns zero to the pointer passed
func setPointerToZero(i *int) {
	*i = 0
}

func main() {
	// Initialize an int with value 1
	i := 1
	fmt.Println("initial:", i)

	// Pass by value
	// This will have no impact
	setValueToZero(i)
	fmt.Println("zeroed value:", i)

	// Pass by pointer
	// This `will` have an impact, as we modify the spot in memory
	setPointerToZero(&i)
	fmt.Println("zeroed pointer:", i)
}
