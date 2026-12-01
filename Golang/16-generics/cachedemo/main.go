package main

import (
	"fmt"
	"time"

	"example.com/tut16/cache"
)

type Quote struct {
	Symbol string
	LTP    float64
}

func main() {
	quotes := cache.New[string, Quote](30 * time.Second)
	calls := 0
	load := func(sym string) (Quote, error) {
		calls++
		return Quote{Symbol: sym, LTP: 1520.5}, nil
	}

	for range 3 {
		q, _ := quotes.GetOrLoad("INFY", load)
		fmt.Printf("%s %.2f\n", q.Symbol, q.LTP)
	}
	fmt.Println("loader calls:", calls)

	// A different cache, different types, same code.
	hits := cache.New[int, []string](time.Minute)
	hits.Set(404, []string{"/old-link", "/favicon.ico"})
	paths, ok := hits.Get(404)
	fmt.Println(paths, ok)

	// hits.Set("404", nil) would not compile: cannot use "404" as int value
}
