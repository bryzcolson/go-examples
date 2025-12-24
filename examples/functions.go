package main

import "fmt"

// Functions are declared using the `func` keyword
// Parameters are declared using `name type` syntax, just like variables
// The return type of the function is declared after all parameters
func add(a int, b int) int {
	return a + b
}

// Explicit typing for multiple parameters of the same type can
// be omitted until the last argument of that type
func add3(a, b, c int) int {
	return a + b + c
}

// Variadic functions have type `...type` and take an arbitrary number of arguments
func sum(nums ...int) int {
	// `nums` is effectively an `[]int`
	fmt.Println("args:", nums)

	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}

// Functions can also return multiple values
func vals() (int, int) {
	return 1, 2
}

func main() {
	// Multiple assignment destructures the return values
	a, b := vals()
	fmt.Println("a =", a, "b =", b)

	// We can ignore return values by using the blank identifier `_`
	_, c := vals()
	fmt.Println("c =", c)

	ret := add(a, b)
	fmt.Println("1 + 2 =", ret)

	ret = add3(a, b, 3)
	fmt.Println("1 + 2 + 3 =", ret)

	ret = sum(a, b, 3, 4)
	fmt.Println("sum =", ret)
}
