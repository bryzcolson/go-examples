package main

import "fmt"

func main() {
	// Basic example of an if statement
	if 8%4 == 0 {
		fmt.Println("8 is divisible by 4")
	}

	// If statements can be followed by else statements
	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd")
	}

	// Statements can precede conditionals as though a code block
	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		// Multiple conditions can be tested with an `else-if` statement
		fmt.Println(num, "has one digit")
	} else {
		fmt.Println(num, "has multiple digits")
	}
}
