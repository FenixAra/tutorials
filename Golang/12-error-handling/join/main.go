package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrEmpty = errors.New("empty value")

type Link struct {
	Code string
	URL  string
}

func validate(l Link) error {
	var errs []error
	if l.Code == "" {
		errs = append(errs, fmt.Errorf("code: %w", ErrEmpty))
	} else if strings.ContainsAny(l.Code, " /") {
		errs = append(errs, errors.New("code: no spaces or slashes"))
	}
	if l.URL == "" {
		errs = append(errs, fmt.Errorf("url: %w", ErrEmpty))
	} else if u, err := url.Parse(l.URL); err != nil || u.Scheme == "" {
		errs = append(errs, errors.New("url: needs a scheme like https://"))
	}
	return errors.Join(errs...) // nil when errs is empty
}

func main() {
	fmt.Println(validate(Link{Code: "go", URL: "https://go.dev"}))

	err := validate(Link{Code: "a b", URL: ""})
	fmt.Println(err)
	fmt.Println("has empty:", errors.Is(err, ErrEmpty))

	// %w more than once also builds a multi-error.
	both := fmt.Errorf("save failed: %w; cleanup failed: %w", ErrEmpty, errors.New("disk full"))
	fmt.Println(both, errors.Is(both, ErrEmpty))
}
