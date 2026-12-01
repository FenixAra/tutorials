package main

import (
	"errors"
	"fmt"
)

type QuotaError struct{ Limit int }

func (e QuotaError) Error() string { return fmt.Sprintf("quota of %d exceeded", e.Limit) }

func main() {
	qe := &QuotaError{Limit: 100}
	err := fmt.Errorf("create link: %w", qe)
	fmt.Println(err)

	var target QuotaError
	fmt.Println("errors.As value:", errors.As(err, &target))
}
