package main

import "fmt"

func main() {
	// String concatenation
	fmt.Println("go" + "lang")

	// Integers
	// Note that using `fmt.Println(a, b)` inserts a space between a and b
	fmt.Println("1 + 1 =", 1+1)

	// Floats
	fmt.Println("7.0 / 3.0 =", 7.0/3.0)

	// Booleans
	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)
}
