package main

import (
	"errors"
	"fmt"
	"strconv"
)

func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return "int " + strconv.Itoa(x*2)
	case string:
		return fmt.Sprintf("string of %d bytes", len(x))
	case []string:
		return fmt.Sprintf("%d strings", len(x))
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	default:
		return fmt.Sprintf("something else (%T)", x)
	}
}

type code string

func (c code) String() string { return "code " + string(c) }

func main() {
	for _, v := range []any{21, "hello", []string{"a", "b"}, errors.New("boom"), code("x1"), 3.5, nil} {
		fmt.Println(describe(v))
	}

	var v any = "shorty"
	s, ok := v.(string)
	fmt.Println(s, ok)
	n, ok := v.(int)
	fmt.Println(n, ok)
}
