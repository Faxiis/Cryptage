package main

import "fmt"

// Shift a single character by the given shift number.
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
// A positive shift encodes, a negative shift decodes.
func caesarCipher(text string, shift int) string {
	// Convert the string to a slice of runes to handle Unicode characters
	runes := []rune(text)
	// Shift each character
	for i, c := range runes {
		runes[i] = shiftChar(c, shift)
	}
	return string(runes)
}

// Apply the Vigenère cipher to the text with the given key.
// If encode is true, encode the text; if false, decode it.
// The key is repeated as necessary to match the length of the text.
func vigenereCipher(text, key string, encode bool) string {
	// Convert the string to a slice of runes to handle Unicode characters
	runes := []rune(text)
	keyRunes := []rune(key)
	keyLen := len(keyRunes)

	// Prepare a slice to hold the result
	result := make([]rune, len(runes))

	for i, c := range runes {
		// Get the corresponding character from the key
		k := keyRunes[i%keyLen]

		// Determine the shift based on the key character
		var shift int
		if k >= 'a' && k <= 'z' {
			shift = int(k - 'a')
		} else if k >= 'A' && k <= 'Z' {
			shift = int(k - 'A')
		} else {
			shift = 0
		}
		if !encode {
			shift = -shift
		}
		result[i] = shiftChar(c, shift)
	}
	return string(result)
}

func main() {
	str := "Prolifique"

	// César cipher example
	caesarEncoded := caesarCipher(str, 3)
	caesarDecoded := caesarCipher(caesarEncoded, -3)
	fmt.Println("original:", str)
	fmt.Println("César encodé  :", caesarEncoded)
	fmt.Println("César décodé  :", caesarDecoded)

	// Vigenère cipher example
	cle := "KEY"
	vigenereEncoded := vigenereCipher(str, cle, false)
	vigenereDecoded := vigenereCipher(vigenereEncoded, cle, true)
	fmt.Println("Vigenère encodé:", vigenereEncoded)
	fmt.Println("Vigenère décodé:", vigenereDecoded)
}
