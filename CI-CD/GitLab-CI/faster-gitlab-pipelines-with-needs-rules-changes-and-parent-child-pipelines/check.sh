#!/bin/sh
# Builds a throwaway monorepo (repo/ + shorty as services/shorty), then checks
# the parent pipeline and what ci/generate.sh prints for three kinds of change.
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
CILOCAL=${CILOCAL:-gitlab-ci-local}
W=$(mktemp -d)
cp -R "$HERE/repo/." "$W/"
mkdir -p "$W/services/shorty"
cp -R "$HERE/../../../shorty/." "$W/services/shorty/"
cd "$W"
git init -q -b main
git remote add origin https://gitlab.example.com/demo/monorepo.git
g() { git -c user.email=a@example.com -c user.name=a "$@"; }
g add -A && g commit -qm "initial"
main=$(git rev-parse HEAD)
# gitlab-ci-local diffs rules:changes against origin/main, fake it.
git update-ref refs/remotes/origin/main "$main"
git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main

parent() {
  echo "== parent pipeline, $1"
  "$CILOCAL" --list --ignore-predefined-vars CI_PIPELINE_SOURCE --variable CI_PIPELINE_SOURCE=merge_request_event --variable CI_MERGE_REQUEST_IID=1 
}

"$CILOCAL" --file ci/terraform.yml --list >/dev/null && echo "ci/terraform.yml valid"

show() {
  echo "== $1"
  CI_COMMIT_BEFORE_SHA=$2 sh ci/generate.sh > child.yml
  grep -E '^[a-z].*:$' child.yml
  "$CILOCAL" --file child.yml --list >/dev/null && echo "child.yml valid"
}

g checkout -qb docs-only
echo "one more line" >> docs/index.md && g commit -qam "docs"
parent "MR that only touches docs/"
show "docs only changed" "$main"

g checkout -q main && g checkout -qb hello-fix
sed -i.bak 's/hello from the monorepo/hello again/' services/hello/main.go && rm services/hello/main.go.bak
g commit -qam "hello"
show "only services/hello changed" "$main"

g checkout -q main && g checkout -qb tf-change
echo '# change' >> deploy/terraform/main.tf && g commit -qam "tf"
parent "MR that touches deploy/terraform/"

show "no base (new branch)" "0000000000000000000000000000000000000000"
echo "workdir: $W"
