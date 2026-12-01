# Golang Tutorial 7: Structs in Go

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-7-structures-in-golang/

# Structs in Go (part 7)

Runnable examples for https://fenixara.com/golang-tutorial-7-structures-in-golang/
Tested with go1.27.3 darwin/arm64.

```bash
go run ./define
go run ./copies
go run ./embedding
go run notaperson/main.go   # fails on purpose: an Employee is not a Person
go run ./jsontags
go run ./compare
go run ./exercise
```

`notaperson/main.go` has a `//go:build ignore` line so `go vet ./...` and `go build ./...` skip it.

Checks: `gofmt -l .` (no output) and `go vet ./...`.
