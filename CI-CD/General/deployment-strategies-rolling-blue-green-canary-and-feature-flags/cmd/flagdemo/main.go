// flagdemo prints which of shorty's seeded link codes get a flag.
//
//	SHORTY_FLAGS="link_expiry=50" go run ./cmd/flagdemo
package main

import (
	"fmt"
	"os"

	"github.com/fenixara/shorty-flags/flags"
)

func main() {
	f := flags.Parse(os.Getenv("SHORTY_FLAGS"))
	for _, code := range []string{"golang", "pgx", "sqlc", "blog"} {
		fmt.Printf("%-7s link_expiry=%v\n", code, f.Enabled("link_expiry", code))
	}
}
