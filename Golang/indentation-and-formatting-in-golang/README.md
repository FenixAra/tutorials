# Indentation and formatting in golang

Code for the fenixara.com tutorial: https://fenixara.com/indentation-and-formatting-in-golang/

# Indentation and formatting in golang (code for the post)

Go 1.27.3. One module, `example.com/formatting`.

- `tidy/` is a normal program in the shape gofmt leaves it.
- `samples/*.go.txt` are deliberately messy or broken files. They end in `.txt` so that
  `gofmt -l .` and `go vet ./...` on this module stay clean. Copy one to a scratch folder
  as a `.go` file to try it.

```bash
go run ./tidy
gofmt -l .          # prints nothing: everything is formatted
go vet ./...

# the samples, in a scratch folder
S=$PWD/samples; cd "$(mktemp -d)"
cp $S/messy.go.txt messy.go
go run messy.go             # compiles fine, formatting is not the compiler's business
gofmt -l .                  # lists messy.go
gofmt -d messy.go           # shows the diff gofmt would apply
gofmt -w messy.go && gofmt -l .   # fixed, prints nothing

cp $S/simplify.go.txt simplify.go
gofmt -s -d simplify.go     # -s also simplifies composite literals, ranges, slices

cp $S/else.go.txt else.go
go run else.go              # syntax error: else on its own line

cp $S/operator.go.txt operator.go
go run operator.go          # syntax error: || at the start of a line

cp $S/imports.go.txt imports.go
go run golang.org/x/tools/cmd/goimports@v0.53.0 -d imports.go   # adds strings, drops os

# see the tabs
sed -n '7,11p' tidy/main.go | cat -t      # from the module folder
test -z "$(gofmt -l .)" && echo "all formatted"   # a CI style check
```
