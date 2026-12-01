// Package migrations holds the goose SQL migrations, embedded into the binary
// so "shorty migrate up" works from the container image without extra files.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
