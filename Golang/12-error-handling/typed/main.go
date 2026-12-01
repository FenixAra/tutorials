package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// ValidationError carries data the caller can act on.
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Reason
}

func createLink(code, url string) error {
	if len(code) < 3 {
		return &ValidationError{Field: "code", Reason: "must be at least 3 characters"}
	}
	if url == "" {
		return &ValidationError{Field: "url", Reason: "is required"}
	}
	return nil
}

func handler(code, url string) error {
	if err := createLink(code, url); err != nil {
		return fmt.Errorf("create link: %w", err)
	}
	return nil
}

func main() {
	err := handler("ab", "https://example.com")
	fmt.Println(err)

	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("400 bad request, field=%s reason=%s\n", ve.Field, ve.Reason)
	}

	// Go 1.26+: errors.AsType, no target variable needed.
	if ve, ok := errors.AsType[*ValidationError](handler("abc", "")); ok {
		fmt.Println("field from AsType:", ve.Field)
	}

	_, err = os.Open("/nope")
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		fmt.Println("op:", pe.Op, "path:", pe.Path, "err:", pe.Err)
	}
}
