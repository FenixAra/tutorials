# Golang Tutorial 4: Conditional statements in Go

Code for the fenixara.com tutorial: https://fenixara.com/conditional-statements-making-decisions-in-golang/

# Conditional statements in Go (part 4)

Runnable examples for https://fenixara.com/conditional-statements-making-decisions-in-golang/
Tested with go1.27.3 darwin/arm64.

```bash
go run ./ifelse
go run ./shortstmt
go run ./switchday
go run ./tagless
go run ./combine
go run ./exercise
go run truthy/main.go   # fails on purpose: non-boolean condition in if statement
```

`truthy/main.go` has a `//go:build ignore` line so `go vet ./...` and `go build ./...` skip it.

Checks: `gofmt -l .` (no output) and `go vet ./...`.
