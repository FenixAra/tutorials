// Package shortcode makes and checks the short codes used in shorty URLs.
package shortcode

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// Alphabet is base62: digits, upper case, lower case.
const Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// DefaultLength gives 62^7 (about 3.5 trillion) possible codes.
const DefaultLength = 7

var (
	ErrTooShort = errors.New("shortcode: code must be 3 to 32 characters")
	ErrBadChar  = errors.New("shortcode: only letters, digits, '-' and '_' are allowed")
	ErrReserved = errors.New("shortcode: code is reserved")
)

// reserved codes would clash with the API routes.
var reserved = map[string]bool{
	"links": true, "healthz": true, "readyz": true, "api": true, "admin": true,
}

var base = big.NewInt(int64(len(Alphabet)))

// Random returns a random base62 code of length n using crypto/rand,
// so codes cannot be guessed from the previous one.
func Random(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		x, err := rand.Int(rand.Reader, base)
		if err != nil {
			return "", err
		}
		b[i] = Alphabet[x.Int64()]
	}
	return string(b), nil
}

// Encode turns a number (for example a database counter) into base62.
// shorty uses Random, Encode is here to compare the two approaches.
func Encode(n uint64) string {
	if n == 0 {
		return string(Alphabet[0])
	}
	var b []byte
	for n > 0 {
		b = append(b, Alphabet[n%62])
		n /= 62
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

// Validate checks a custom code chosen by the user.
func Validate(code string) error {
	if len(code) < 3 || len(code) > 32 {
		return ErrTooShort
	}
	for _, c := range code {
		switch {
		case c >= '0' && c <= '9', c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c == '-', c == '_':
		default:
			return ErrBadChar
		}
	}
	if reserved[code] {
		return ErrReserved
	}
	return nil
}
