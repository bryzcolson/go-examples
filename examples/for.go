package main

import "fmt"

func main() {
	// Most basic type of for loop, similar to a while loop
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}

	// Traditional for loop with initializer, condition, and increment
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}

	// The `range` keyword will iterate `n` times for `range n`
	for i := range 3 {
		fmt.Println("range", i)
	}

	// Infinite for loops have no initializer, condition, or increment
	for {
		fmt.Println("loop")
		break
	}

	for n := range 6 {
		// Continue statements allow continuing through to the next iteration
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}
