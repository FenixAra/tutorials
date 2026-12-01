# Naming conventions in golang

Code for the fenixara.com tutorial: https://fenixara.com/naming-conventions-in-golang-a-comprehensive-guide/

# Naming conventions in golang (code for the post)

Go 1.27.3. Module `example.com/naming`.

- `store/` a package with exported and unexported names, a getter without Get, a one-method interface
- `shop/`  uses store
- `samples/*.go.txt` files with bad names or broken code (kept as .txt so the module stays clean)

```bash
go run ./shop
gofmt -l . && go vet ./...

# unexported names from another package: copy the sample into a peek/ folder inside the module
mkdir peek && cp samples/peek.go.txt peek/main.go
go run ./peek          # p.price undefined, undefined: store.cleanName
rm -rf peek

# the rest, in a scratch folder
S=$PWD/samples; cd "$(mktemp -d)"
cp $S/shadow.go.txt shadow.go && go run shadow.go      # len shadowed by a variable
cp $S/keyword.go.txt keyword.go && go run keyword.go   # type is a keyword
cp $S/badnames.go.txt badnames.go
go vet badnames.go                                     # clean: vet doesn't check names
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
staticcheck badnames.go                                # default checks: ST1012, ST1006
staticcheck -checks all badnames.go                    # adds ST1003 naming checks
```
