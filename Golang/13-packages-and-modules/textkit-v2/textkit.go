// Package textkit v2 changes Truncate to return whether it cut anything.
// That breaks callers, so it gets a new major version and import path.
package textkit

import "strings"

// Truncate cuts s to at most n runes and reports whether it cut something.
func Truncate(s string, n int) (string, bool) {
	r := []rune(s)
	if len(r) <= n {
		return s, false
	}
	return strings.TrimSpace(string(r[:n])) + "...", true
}
