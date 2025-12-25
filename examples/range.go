package main

import "fmt"

// `range` iterates over the elements of built-in types
// like elements of an array,
// key-value pairs of a map,
// or characters of a string
func main() {
	nums := []int{2, 3, 4}
	sum := 0
	// Use `range` to iterate over a slice of numbers
	// `range` also gives us index in addition to element
	for idx, num := range nums {
		fmt.Println("val at idx", idx, "is", num)
		sum += num
	}
	fmt.Println("sum is", sum)

	// `range` can also iterate over key-value pairs in maps
	kvs := map[string]string{"a": "apple", "b": "banana"}
	for k, v := range kvs {
		fmt.Println("key", k, "maps to value", v)
	}

	// `range` iterates over chars (runes) of a string
	// First value is index of byte array of the rune
	// Second value is the rune itself
	for i, c := range "go" {
		fmt.Println(i, c)
	}
}
