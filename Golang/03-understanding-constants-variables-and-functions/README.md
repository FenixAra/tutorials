# Golang Tutorial 3: Understanding constants, variables and functions in golang

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-3-understanding-constants-variables-and-functions-in-golang/

# Golang Tutorial 3: constants, variables and functions (code)

Tested with go1.27.3 darwin/arm64.

```bash
go run ./constants
go run ./variables
go run ./functions
gofmt -l . && go vet ./...
```

The files in `oops/` do not compile on purpose (they carry `//go:build ignore`
so `go vet ./...` skips them). Run them one by one to see the errors:

```bash
go run oops/assign_const.go   # cannot assign to MaxRetries
go run oops/typed_const.go    # cannot use TimeoutSeconds (constant 30 of type int64) as int value
go run oops/unused_var.go     # declared and not used: discount
```
