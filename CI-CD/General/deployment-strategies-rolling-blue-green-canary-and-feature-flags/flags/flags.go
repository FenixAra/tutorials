// Package flags is a tiny percentage based feature flag for shorty.
//
// Flags come from one env var, e.g. SHORTY_FLAGS="link_expiry=10,new_redirect=100".
// The number is the percent of keys (users, link codes) that get the feature.
package flags

import (
	"hash/fnv"
	"strconv"
	"strings"
)

// Flags maps a flag name to a rollout percent (0..100).
type Flags map[string]int

// Parse reads "name=percent,name=percent". Bad entries are skipped, so a typo
// turns a flag off instead of crashing the service.
func Parse(s string) Flags {
	f := Flags{}
	for _, part := range strings.Split(s, ",") {
		name, pct, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || name == "" {
			continue
		}
		n, err := strconv.Atoi(pct)
		if err != nil {
			continue
		}
		f[name] = min(max(n, 0), 100)
	}
	return f
}

// Enabled says if the flag is on for this key. The same key always lands in
// the same bucket, so a user doesn't flip between old and new on every request.
func (f Flags) Enabled(name, key string) bool {
	pct := f[name]
	if pct <= 0 {
		return false
	}
	if pct >= 100 {
		return true
	}
	return bucket(name, key) < pct
}

// bucket hashes name and key into 0..99. The flag name is part of the hash so
// that the same 10% of users don't get every new feature first.
func bucket(name, key string) int {
	h := fnv.New32a()
	h.Write([]byte(name))
	h.Write([]byte{0})
	h.Write([]byte(key))
	return int(h.Sum32() % 100)
}
