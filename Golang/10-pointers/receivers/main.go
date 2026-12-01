package main

import "fmt"

type Counter struct {
	name string
	n    int
}

// Value receiver: works on a copy.
func (c Counter) IncValue() { c.n++ }

// Pointer receiver: changes the original.
func (c *Counter) Inc() { c.n++ }

func (c Counter) String() string { return fmt.Sprintf("%s=%d", c.name, c.n) }

func main() {
	c := Counter{name: "clicks"}
	c.IncValue()
	c.IncValue()
	fmt.Println(c)

	c.Inc() // Go takes &c for us
	c.Inc()
	fmt.Println(c)

	cp := &c
	cp.Inc()
	fmt.Println(cp.String(), c.String())

	counters := map[string]Counter{"home": {name: "home"}}
	// counters["home"].Inc() does not compile: cannot take the address of a map value
	h := counters["home"]
	h.Inc()
	counters["home"] = h
	fmt.Println(counters["home"])
}
