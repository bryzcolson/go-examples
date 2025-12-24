package main

import (
	"fmt"
	"maps"
)

func main() {
	// Maps, like slices, are initialized using `make`
	// Syntax: `map[key-type]value-type`
	m := make(map[string]int)

	// Key-value pairs are inserted into the map using `m[key] = value`
	m["key1"] = 1
	m["key2"] = 2
	fmt.Println(m)

	// Values are retrieved from a map using `value := m[key]`
	val1 := m["key1"]
	fmt.Println("val1:", val1)

	// Value retrieval returns a second value, which is a boolean
	// that indicates whether or not the key was present
	val3, ok := m["key3"]
	if !ok {
		// If the key does not exist, the zero-value will be returned
		fmt.Println("Key not found! Defaulting to", val3)
	}

	// Maps can also be initialized literally
	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n)

	// The `maps` package contains utility functions
	n2 := map[string]int{"foo": 1, "bar": 2}
	if maps.Equal(n, n2) {
		fmt.Println("n == n2")
	}
}
