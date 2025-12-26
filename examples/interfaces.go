package main

import (
	"fmt"
	"math"
)

// ========== RECTANGLE ==========

type rectangle struct {
	width, height float64
}

func (r rectangle) area() float64 {
	return r.width * r.height
}

func (r rectangle) perimeter() float64 {
	return (2 * r.width) + (2 * r.height)
}

// ========== CIRCLE ==========

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * math.Pi * c.radius
}

// ========== GEOMETRY ==========

// An interface is defined with two methods, `area` and `perimeter`
// An interface is implemented by a struct when all methods defined
// by the interface are declared on the struct
// Since both `rectangle` and `circle` have the methods declared
// in the `geometry` interface, their instances will be `geometry` objects
type geometry interface {
	area() float64
	perimeter() float64
}

func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.perimeter())
}

func detectCircle(g geometry) {
	// This is an example of a type assertion
	if c, ok := g.(circle); ok {
		fmt.Println("circle with radius", c.radius)
	}
}

// ========== MAIN ==========

func main() {
	r := rectangle{3, 4}
	c := circle{5}

	// Since both `rectangle` and `circle` are `geometry`,
	// we can use them as an argument for `measure`
	measure(r)
	measure(c)

	detectCircle(r)
	detectCircle(c)
}
