#!/usr/bin/env bash
# What I ran for the post: build shorty's image twice from one commit without Docker, compare digests,
# then "promote" by tag and by copy. Needs crane + registry (go-containerregistry v0.22.1):
#   go install github.com/google/go-containerregistry/cmd/{crane,registry}@v0.22.1
#   registry -port 5323     # throwaway in-memory registry, in another terminal
set -euo pipefail
R=localhost:5323
SHA=$(git -C "${SHORTY_DIR:?git checkout of shorty}" rev-parse HEAD)

build() { # $1 = output tag
  mkdir -p img/root
  (cd "$SHORTY_DIR" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath \
    -ldflags "-s -w -X main.version=$SHA" -o "$OLDPWD/img/root/shorty" ./cmd/shorty)
  shasum -a 256 img/root/shorty
  tar -C img/root -cf img/layer.tar shorty
  crane append --platform linux/arm64 --base gcr.io/distroless/static-debian13:nonroot \
    -f img/layer.tar -t "$R/shorty:tmp"
  crane mutate "$R/shorty:tmp" --cmd /shorty,serve --user 65532:65532 --exposed-ports 8080 -t "$1"
}

build "$R/shorty:$SHA"
sleep 2
build "$R/shorty:rebuild"
crane digest "$R/shorty:$SHA"
crane digest "$R/shorty:rebuild"      # different, although the binary hash above is the same

crane tag "$R/shorty:$SHA" staging    # promote by adding a tag: same digest
crane digest "$R/shorty:staging"
crane copy "$R/shorty:$SHA" "$R/prod/shorty:$SHA"   # promote to another repo/registry: same digest
crane digest "$R/prod/shorty:$SHA"
