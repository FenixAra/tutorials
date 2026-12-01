// Package shortcode turns numeric IDs into short base62 codes and back.
package shortcode

import (
	"errors"
	"math"
	"strings"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var ErrInvalid = errors.New("invalid short code")

func Encode(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append(b, alphabet[n%62])
		n /= 62
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func Decode(s string) (uint64, error) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, ErrInvalid // no leading zeros, "007" must not equal "7"
	}
	var n uint64
	for _, r := range s {
		i := strings.IndexRune(alphabet, r)
		if i < 0 {
			return 0, ErrInvalid
		}
		if n > (math.MaxUint64-uint64(i))/62 {
			return 0, ErrInvalid // would overflow uint64
		}
		n = n*62 + uint64(i)
	}
	return n, nil
}
