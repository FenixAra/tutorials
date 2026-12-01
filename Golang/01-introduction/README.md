# Golang Tutorial 1: Introduction

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-1-introduction/

# Golang Tutorial 1: Introduction (code)

Tested with go1.27.3 darwin/arm64 (Homebrew).

```bash
go version
go env GOPATH GOMODCACHE GOTOOLCHAIN
go run ./hello
go build -o bin/hello ./hello && ./bin/hello
go run ./goinfo
gofmt -l . && go vet ./...
```

Starting a project from scratch (what the post does):

```bash
mkdir hello && cd hello
go mod init example.com/hello
# write main.go
go run .
```

The gofmt and "imported and not used" demos in the post/video use a throwaway
folder (`mktemp -d`), so this module stays gofmt and vet clean.
