#!/usr/bin/env bash
# Local demo: conventional commits, annotated tags, git describe, goreleaser check/snapshot.
# Run from a copy of shorty (shorty/ at the root of this repo) in an empty directory.
set -euo pipefail
git init -q -b main
git add -A && git commit -qm "feat: first version of shorty"
git tag -a v0.1.0 -m "v0.1.0"
echo x >> README.md && git commit -qam "fix(api): return 422 for a bad custom code"
echo y >> README.md && git commit -qam "feat(links): add DELETE /links/{code}"
echo z >> README.md && git commit -qam "docs: explain REDIS_URL"
git describe --tags
git log --oneline v0.1.0..HEAD
git remote add origin https://github.com/fenixara/shorty.git   # goreleaser check needs a remote
goreleaser check
goreleaser release --snapshot --clean
git tag -a v0.2.0 -m "v0.2.0"
goreleaser release --clean --skip=publish,announce,before
cat dist/CHANGELOG.md
echo "dist/" >> .gitignore    # an untracked dist/ marks every later go build as +dirty
