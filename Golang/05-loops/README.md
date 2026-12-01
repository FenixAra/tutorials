# Golang Tutorial 5: Loops in Go

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-5-mastering-loops-for-efficient-iteration-in-golang/

# Loops in Go (part 5)

Runnable examples for https://fenixara.com/golang-tutorial-5-mastering-loops-for-efficient-iteration-in-golang/
Tested with go1.27.3 darwin/arm64.

```bash
go run ./counting
go run ./ranges
go run ./while
go run ./forever      # takes about 0.6 s
go run ./control
go run ./labels
go run ./closures
go run ./oldloopvar   # same code with Go 1.21 loop rules (//go:build go1.21): prints i = 3 three times
go run ./exercise
```

Checks: `gofmt -l .` (no output) and `go vet ./...`.
