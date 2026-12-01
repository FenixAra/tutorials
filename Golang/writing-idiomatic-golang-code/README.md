# Writing idiomatic golang code

Code for the fenixara.com tutorial: https://fenixara.com/writing-idiomatic-golang-code/

# Writing idiomatic golang code (code for the post)

Go 1.27.3. Module `example.com/idiomatic`.

- `price/`        a small package: doc comments, plain functions, wrapped errors, table tests
- `shop/`         uses price; grouped imports, errors.Is, early continue
- `earlyreturn/`  the same validation written nested and with early returns
- `ctxtimeout/`   a slow call with a context deadline
- `samples/*.go.txt` deliberately unidiomatic files (kept as .txt so the module stays clean)

```bash
go run ./shop
go run ./earlyreturn
go run ./ctxtimeout
go doc ./price
go doc ./price Parse
go test ./...
go test -v ./price
gofmt -l .
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...   # clean

# samples, in a scratch folder
S=$PWD/samples; cd "$(mktemp -d)"
cp $S/imports.go.txt imports.go
gofmt -d imports.go                                       # only sorts
go run golang.org/x/tools/cmd/goimports@v0.53.0 -local example.com -d imports.go   # sorts and groups

cp $S/lint.go.txt lint.go
go run lint.go
go vet lint.go                                            # Println with %s
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
staticcheck lint.go                                       # S1003, S1028, S1002
```
