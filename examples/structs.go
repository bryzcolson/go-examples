package main

import "fmt"

// A struct in go is a typed collection of fields
type person struct {
	name string
	age  int
}

// We can write a function to default initialize a person with age 42
func newPerson(name string) *person {
	p := person{name: name}
	p.age = 42
	return &p
}

func main() {
	// When creating a struct, fields can implicitly initialized...
	fmt.Println(person{"Bob", 20})
	// ...or explicitly initialized
	fmt.Println(person{name: "Alice", age: 30})

	// Omitted fields are zero-valued
	fmt.Println(person{name: "Fred"})

	// Using the `&` prefix returns a pointer to the struct
	fmt.Println(&person{name: "Ann", age: 40})

	// Using our default initilization function (more idiomatic)
	fmt.Println(newPerson("Jon"))

	// Struct fields are accessed with a `.`
	s := person{"Sean", 50}
	fmt.Println(s.name)

	// Pointers are automatically dereferenced when using dot syntax
	sp := &s
	fmt.Println(sp.age)

	// Struct fields are mutable
	sp.age = 51
	fmt.Println(sp.age)

	// Structs can also be anonymous
	// This technique is commonly used in table-driven tests
	dog := struct {
		name   string
		isGood bool
	}{"Rex", true}
	fmt.Println(dog)
}
