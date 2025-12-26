package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// "Hello" in Thai
	const s = "สวัสดี"
	// The number of bytes stored in the string
	fmt.Println(len(s))

	// Runes of a string can be accessed through indexing
	for i := 0; i < len(s); i++ {
		fmt.Printf("rune at %d is %x\n", i, s[i])
	}
	// Number of UTF-8 characters in string
	fmt.Println("Rune count:", utf8.RuneCountInString(s))

	// Using `range` on a string returns index and rune
	for idx, rune := range s {
		fmt.Printf("%#U starts at %d\n", rune, idx)
		examineRune(rune)
	}
}

func examineRune(r rune) {
	// Values enclosed in single quotes are rune literals
	if r == 'ส' {
		fmt.Println("found so sua")
	}
}
