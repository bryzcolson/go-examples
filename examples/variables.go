package main

import "fmt"

func main() {
	// Variables are declared with `var`
	var a = "init"
	fmt.Println(a)

	// You can declare multiple variables at once
	// Variables are typed after they are named
	var b, c int = 1, 2
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	// Variables can be declared without being initialized
	// The value uninitialized variables take on is called their zero-value
	var e int
	fmt.Println(e)

	// The `:=` operator declares and initializes a variable
	f := "apple"
	fmt.Println(f)
}
