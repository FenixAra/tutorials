# Golang Tutorial 2: Setting up golang

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-part-2/

# Golang Tutorial 2: Setting up golang (code)

Tested with go1.27.3 darwin/arm64, gobrew (go install, latest), Delve 1.27.2.

```bash
go run ./version                        # built with go1.27.3
GOTOOLCHAIN=go1.26.0 go version         # go version go1.26.0 ...
GOTOOLCHAIN=go1.26.0 go run ./version   # fails: go.mod requires go >= 1.27
(cd pinned && go run .)                 # pinned/go.mod has toolchain go1.27.4
go run ./average                        # average: 82 (the bug)
go run ./averagefixed                   # average: 82.33333333333333
```

Tools:

```bash
go install github.com/kevincobain2000/gobrew/cmd/gobrew@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```

gobrew (the video runs it with HOME pointed at a scratch folder so the real
~/.gobrew is untouched):

```bash
export PATH="$HOME/.gobrew/current/bin:$HOME/.gobrew/bin:$PATH"
gobrew use 1.26@latest
gobrew list
go version
```

Delve, scripted (the same commands you type at the (dlv) prompt):

```bash
printf 'break average/main.go:12\ncontinue\nprint total\nprint len(nums)\nprint avg\nexit\n' \
  | dlv debug ./average --allow-non-terminal-interactive=true
```

`pinned/` is its own module, so `go vet ./...` at the root skips it; run
`cd pinned && go vet ./...` for it.
