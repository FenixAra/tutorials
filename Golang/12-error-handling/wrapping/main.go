package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// ErrNotFound is a sentinel error: callers compare against it with errors.Is.
var ErrNotFound = errors.New("link not found")

var links = map[string]string{"go": "https://go.dev"}

func lookup(code string) (string, error) {
	url, ok := links[code]
	if !ok {
		return "", fmt.Errorf("lookup %q: %w", code, ErrNotFound)
	}
	return url, nil
}

func loadConfig(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return b, nil
}

func main() {
	_, err := lookup("xyz")
	fmt.Println(err)
	fmt.Println("== ErrNotFound:", err == ErrNotFound)
	fmt.Println("errors.Is:", errors.Is(err, ErrNotFound))
	fmt.Println("unwrapped:", errors.Unwrap(err))

	_, err = loadConfig("/nope/shorty.yaml")
	fmt.Println(err)
	fmt.Println("is fs.ErrNotExist:", errors.Is(err, fs.ErrNotExist))

	// %v instead of %w keeps the text but drops the chain.
	flat := fmt.Errorf("lookup: %v", ErrNotFound)
	fmt.Println("flattened, errors.Is:", errors.Is(flat, ErrNotFound))
}
