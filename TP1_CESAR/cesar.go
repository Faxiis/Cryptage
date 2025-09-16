package main

import "fmt"

// Shift a single character by the given shift.
func shiftChar(c rune, shift int) rune {
	// Determine the base (a or A) for the wrap
	var base rune

	// Check if c is an uppercase or lowercase letter
	switch {
	case c >= 'a' && c <= 'z':
		base = 'a'
	case c >= 'A' && c <= 'Z':
		base = 'A'
	default:
		return c
	}

	// Calculate the position of c in the alphabet (0-25)
	pos := int(c-base) + shift
	// Wrap around using modulo arithmetic
	pos = ((pos % 26) + 26) % 26
	// Return the shifted character
	return base + rune(pos)
}

// Apply the Caesar cipher to the text with a shift.
func cipher(text string, shift int) string {
	// Convert the string to a slice of runes to handle Unicode characters
	runes := []rune(text)
	// Shift each character
	for i, c := range runes {
		runes[i] = shiftChar(c, shift)
	}
	return string(runes)
}

func main() {
	orig := "ABC"
	encoded := cipher(orig, 3)
	decoded := cipher(encoded, -3)
	fmt.Println("original:", orig)
	fmt.Println("encodé  :", encoded)
	fmt.Println("décodé  :", decoded)
}
