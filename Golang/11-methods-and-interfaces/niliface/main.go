package main

import "fmt"

type NotFound struct{ Code string }

func (e *NotFound) Error() string { return "not found: " + e.Code }

func findBad(code string) error {
	var err *NotFound // nil pointer
	if code == "" {
		err = &NotFound{Code: code}
	}
	return err // an interface holding (*NotFound)(nil) is NOT nil
}

func findGood(code string) error {
	if code == "" {
		return &NotFound{Code: code}
	}
	return nil
}

func main() {
	err := findBad("abc")
	fmt.Println("bad: err == nil?", err == nil)
	fmt.Printf("bad: %T %v\n", err, err == (*NotFound)(nil))

	err = findGood("abc")
	fmt.Println("good: err == nil?", err == nil)
}
