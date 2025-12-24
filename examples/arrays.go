package main

import "fmt"

func main() {
	// A 5-element array is initialized empty
	var a [5]int
	fmt.Println("empty:", a)

	// Array indices can be set individually
	a[4] = 100
	fmt.Println("set:", a)
	fmt.Println("get:", a[4])
	fmt.Println("length of a:", len(a))

	// Arrays can also be initialized literally
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("literal:", b)

	// Let the compiler figure out the array's size using `[...]`
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("literal:", b)

	// Array elements can be initialized as the zero-value by skipping to the `n` index
	// [...]int{0, n: ...}`
	b = [...]int{100, 3: 400, 500}
	fmt.Println("zeroed:", b)

	// Two-dimensional arrays
	var twoDim [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoDim[i][j] = i + j
		}
	}
	fmt.Println("twoDim:", twoDim)

	// Two-dimensional arrays can also be initialized literally
	twoDim = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("twoDim:", twoDim)
}
