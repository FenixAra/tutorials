#!/bin/sh
# Copies shorty into a throwaway git repo with these CI files and validates both pipelines.
# Needs: gitlab-ci-local (or set CILOCAL), actionlint on PATH, go.
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
SHORTY=$HERE/../../../shorty
CILOCAL=${CILOCAL:-gitlab-ci-local}
W=$(mktemp -d)
cp -R "$SHORTY"/. "$W"/
cp "$HERE/.gitlab-ci.yml" "$W"/
mkdir -p "$W/.github/workflows" && cp "$HERE/.github/workflows/ci.yml" "$W/.github/workflows/"
cd "$W"
git init -q -b main && git remote add origin https://gitlab.example.com/demo/shorty.git && git add -A && git -c user.email=a@example.com -c user.name=a commit -qm init
echo "== gitlab-ci-local --list"; "$CILOCAL" --list
echo "== actionlint"; actionlint && echo "actionlint ok"
echo "== go vet / gofmt / go test -race (what both test jobs run)"
go vet ./... && test -z "$(gofmt -l $(go list -f '{{.Dir}}' ./...))" && go test -race -count=1 ./...
echo "workdir: $W"
