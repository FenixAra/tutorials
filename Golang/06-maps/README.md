# Golang Tutorial 6: Maps in Go

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-6-maps-efficient-associative-data-structures-in-golang/

# Maps in Go (part 6)

Runnable examples for https://fenixara.com/golang-tutorial-6-maps-efficient-associative-data-structures-in-golang/
Tested with go1.27.3 darwin/arm64.

```bash
go run ./basics
go run ./commaok
go run -trimpath ./nilmap   # panics on purpose: assignment to entry in nil map (exit status 2)
go run ./order              # the first three lines change from run to run
go run ./wordcount
go run ./structvalues
go run ./sharing
go run ./exercise
```

`-trimpath` only shortens the file path in the panic message.

Checks: `gofmt -l .` (no output) and `go vet ./...`.
