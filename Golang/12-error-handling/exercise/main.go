package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrEmptyLine = errors.New("empty line")

type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string { return "line " + strconv.Itoa(e.Line) + ": " + e.Err.Error() }
func (e *LineError) Unwrap() error { return e.Err }

// sumLines adds one integer per line and reports every bad line.
func sumLines(input string) (int, error) {
	var total int
	var errs []error
	for i, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			errs = append(errs, &LineError{Line: i + 1, Err: ErrEmptyLine})
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			errs = append(errs, &LineError{Line: i + 1, Err: err})
			continue
		}
		total += n
	}
	return total, errors.Join(errs...)
}

func main() {
	total, err := sumLines("10\n20\nabc\n\n5")
	fmt.Println("total:", total)
	fmt.Println(err)
	fmt.Println("any empty line?", errors.Is(err, ErrEmptyLine))
	if le, ok := errors.AsType[*LineError](err); ok {
		fmt.Println("first bad line:", le.Line)
	}
}
