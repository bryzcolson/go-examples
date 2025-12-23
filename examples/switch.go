package main

import (
	"fmt"
	"time"
)

func main() {
	i := 2
	fmt.Print("Write ", i, " as ")
	// Basic switch statement with three cases
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	switch time.Now().Weekday() {
	// You can use commas to cover multiple cases in the same statement
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	// The `default` case covers those not covered by explicitly listed cases
	default:
		fmt.Println("It's a weekday...")
	}

	// Switch statements can be used on types instead of values
	whatAmI := func(i interface{}) {
		switch t := i.(type) {
		case bool:
			fmt.Println("I'm a bool")
		case int:
			fmt.Println("I'm an int")
		default:
			fmt.Printf("Don't know type %T\n", t)
		}
	}
	whatAmI(true)
	whatAmI(1)
	whatAmI("hey")
}
