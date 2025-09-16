package main

import "testing"

func TestCesarCipher(t *testing.T) {
	original := "Prolifique"
	shift := 3
	encoded := cesarCipher(original, shift)
	decoded := cesarCipher(encoded, -shift)
	if decoded != original {
		t.Errorf("César déchiffrement échoué: attendu %q, obtenu %q", original, decoded)
	}
}

func TestVigenereCipher(t *testing.T) {
	original := "Prolifique"
	key := "KEY"
	encoded := vigenereCipher(original, key, true)
	decoded := vigenereCipher(encoded, key, false)
	if decoded != original {
		t.Errorf("Vigenère déchiffrement échoué: attendu %q, obtenu %q", original, decoded)
	}
}
