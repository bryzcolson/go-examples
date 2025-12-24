package main

import "fmt"

// Go supports anonymous functions, which can create closures
// This function has type signature `func() int`, which means
// it returns a function that returns an `int`
// The returned function closes over the variable `i`
// This means it "remembers" the value of `i`
func sequence() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

func main() {
	// We call sequence, returning the inner function
	// This function contains its own value for `i`
	// that will be kept consistent for all invocations
	next := sequence()

	fmt.Println(next())
	fmt.Println(next())
	fmt.Println(next())

	// Start all over again from the beginning
	next2 := sequence()
	fmt.Println(next2())
}
