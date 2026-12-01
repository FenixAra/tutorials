// Package price parses rupee amounts and adds up a cart.
// Amounts are kept in paise (int64) so we never round floats.
package price

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrEmpty is returned by Parse for an empty string.
var ErrEmpty = errors.New("empty amount")

// Item is one line in a cart.
type Item struct {
	Name  string
	Paise int64
	Qty   int
}

// Parse turns "149.50" or "Rs 149.50" into paise (14950).
func Parse(s string) (int64, error) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "Rs"))
	if s == "" {
		return 0, ErrEmpty
	}
	rupees, paise, hasDot := strings.Cut(s, ".")
	if len(paise) > 2 {
		return 0, fmt.Errorf("parse %q: more than 2 decimal places", s)
	}
	r, err := strconv.ParseInt(rupees, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	p := int64(0)
	if hasDot {
		p, err = strconv.ParseInt((paise + "0")[:2], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse %q: %w", s, err)
		}
	}
	return r*100 + p, nil
}

// Total adds up the cart. It is a plain function: it needs no state.
func Total(items []Item) int64 {
	var sum int64
	for _, it := range items {
		sum += it.Paise * int64(it.Qty)
	}
	return sum
}

// Format prints paise as rupees, like "Rs 299.00".
func Format(paise int64) string {
	return fmt.Sprintf("Rs %d.%02d", paise/100, paise%100)
}
