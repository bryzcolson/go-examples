package main

import "fmt"

// Declare a rectangle struct with width and height fields
type rect struct {
	width, height int
}

// Methods are declared by stating a receiver
// In this case, the receiver of this method is `r` of type `*rect`
// Pointer-type receivers are useful to avoid copying on method calls
// or to allow for mutation
func (r *rect) area() int {
	return r.width * r.height
}

// Methods can also have value-type receivers
func (r rect) perimeter() int {
	return (2 * r.width) + (2 * r.height)
}

func main() {
	r := rect{10, 5}

	fmt.Println("area:", r.area())
	fmt.Println("perimeter:", r.perimeter())

	rp := &r
	// Go automatically handles conversion between value- and pointer-type receivers
	fmt.Println("area:", rp.area())
	fmt.Println("perimeter:", rp.perimeter())
}
