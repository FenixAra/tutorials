// Package normalize cleans up URLs before we store them.
// It lives under internal/, so only code inside example.com/linkcheck can import it.
package normalize

import (
	"net/url"
	"strings"
)

// URL lower-cases the scheme and host and drops a trailing slash.
func URL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimSuffix(u.Path, "/")
	return u.String(), nil
}
