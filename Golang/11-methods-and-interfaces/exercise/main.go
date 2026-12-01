package main

import (
	"fmt"
	"io"
	"strings"
)

// countingWriter wraps an io.Writer and counts bytes written.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func main() {
	var sb strings.Builder
	cw := &countingWriter{w: &sb}
	fmt.Fprintf(cw, "hello %s\n", "gopher")
	io.WriteString(cw, "two\n")
	fmt.Print(sb.String())
	fmt.Println("bytes:", cw.n)
}
