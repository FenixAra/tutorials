package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// upperReader wraps any io.Reader and upper-cases ASCII letters.
type upperReader struct {
	r io.Reader
}

func (u upperReader) Read(p []byte) (int, error) {
	n, err := u.r.Read(p)
	for i := range n {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}

// countLines works with a file, a string, an HTTP body, anything.
func countLines(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

func main() {
	src := strings.NewReader("hello from go\nsecond line\n")
	if _, err := io.Copy(os.Stdout, upperReader{src}); err != nil {
		fmt.Println("copy:", err)
	}

	n, _ := countLines(strings.NewReader("a\nb\nc\n"))
	fmt.Println("lines:", n)

	f, err := os.Open("reader/main.go")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	n, _ = countLines(f)
	fmt.Println("lines in main.go:", n)
}
