// A different module that tries to reuse the shop's config package.
// The go tool refuses: internal packages are private to their module.
package main

import (
	"fmt"

	"example.com/shop/internal/config"
)

func main() {
	fmt.Println(config.Load().Addr)
}
