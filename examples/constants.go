package main

import (
	"fmt"
	"math"
)

// Const declares a constant variable
const s string = "constant"

func main() {
	fmt.Println(s)

	// `const` statements can also appear within a function
	const n = 500000000

	// Constant expressions perform arithmetic with arbitrary precision
	const d = 3e20 / n
	fmt.Println(d)

	// Constants have no type until given one by an explicit or implicit conversion
	fmt.Println(int64(d))
	fmt.Println(math.Sin(n))
}
