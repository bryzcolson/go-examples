package main

import (
	"fmt"
	"slices"
)

func main() {
	// Unlike arrays, slices are initialized without a size parameter
	// Uninitialized slices are equal to nil and have length 0
	var s []string
	fmt.Println("uninitialized slice:", s)
	fmt.Println("an uninitialized slice is nil:", s == nil)
	fmt.Println("the length of an uninitialized slice is", len(s))

	// Slices can be initialized with a given size and capacity using `make`
	s = make([]string, 3)
	fmt.Println("empty slice:", s)
	fmt.Println("length:", len(s))
	fmt.Println("capacity:", cap(s))

	// Individual elements of slices can be set just like with arrays
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println(s)

	// Slices, being dynamic, can also be appended to
	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println(s)

	// Slices can also be copied using `copy`
	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("copied", c)

	// Slices can be sliced!
	l := s[2:5]
	fmt.Println("sliced slice:", l)

	// This slices all elements up to the index, exclusive
	l = s[:5]
	fmt.Println("beginning slice:", l)

	// This slices all elements starting from the index, inclusive
	l = s[2:]
	fmt.Println("ending slice:", l)

	// Slices can also be initialized literally
	t := []string{"a", "b", "c"}
	fmt.Println(t)

	// The `slices` package includes some useful utility functions
	t2 := []string{"a", "b", "c"}
	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}

	// Slices can also be multi-dimensional
	twoDim := make([][]int, 3)
	for i := range 3 {
		innerLen := i + 1
		twoDim[i] = make([]int, innerLen)
		for j := range innerLen {
			twoDim[i][j] = i + j
		}
	}
	fmt.Println(twoDim)
}
