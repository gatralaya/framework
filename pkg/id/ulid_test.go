// Package id — tes generator ULID.
package id

import "testing"

func TestNewULID(t *testing.T) {
	first, err := NewULID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewULID()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 26 || len(second) != 26 {
		t.Fatalf("panjang ULID = %d dan %d; want 26", len(first), len(second))
	}
	for _, value := range []string{first, second} {
		for _, char := range value {
			if !validCrockford(char) {
				t.Fatalf("ULID mengandung karakter tidak valid: %q", value)
			}
		}
	}
	if first == second {
		t.Fatal("dua ULID baru tidak boleh sama")
	}
}

func validCrockford(char rune) bool {
	return char == '0' || char == '1' || char == '2' || char == '3' ||
		char == '4' || char == '5' || char == '6' || char == '7' ||
		char == '8' || char == '9' ||
		(char >= 'A' && char <= 'H') ||
		(char >= 'J' && char <= 'N') ||
		(char >= 'P' && char <= 'T') ||
		(char >= 'V' && char <= 'Z')
}
