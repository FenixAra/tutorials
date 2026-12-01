// Package textkit has small text helpers shared by several of my tools.
package textkit

import "strings"

// Truncate cuts s to at most n runes and adds "..." when it cut something.
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "..."
}
