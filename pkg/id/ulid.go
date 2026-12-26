// Package id menghasilkan identifier ULID untuk record aplikasi.
package id

import (
	"github.com/oklog/ulid/v2"
)

// NewULID menghasilkan identifier ULID 26 karakter.
func NewULID() (string, error) {
	return ulid.Make().String(), nil
}
