#!/bin/sh
# Prints a child pipeline with lint/test/build jobs for every service under
# services/ that changed. Used by the "generate" job in .gitlab-ci.yml.
set -eu

# What to compare against: the MR base, else the previous commit on the branch.
if [ -n "${CI_MERGE_REQUEST_DIFF_BASE_SHA:-}" ]; then
  base=$CI_MERGE_REQUEST_DIFF_BASE_SHA
elif [ -n "${CI_COMMIT_BEFORE_SHA:-}" ] && [ "$CI_COMMIT_BEFORE_SHA" != "0000000000000000000000000000000000000000" ]; then
  base=$CI_COMMIT_BEFORE_SHA
else
  base=""   # new branch or manual run: build everything
fi

changed_services() {
  for dir in services/*/; do
    svc=$(basename "$dir")
    [ -f "services/$svc/go.mod" ] || continue
    if [ -z "$base" ] || ! git diff --quiet "$base" HEAD -- "services/$svc" ci/generate.sh; then
      echo "$svc"
    fi
  done
}

svcs=$(changed_services)

echo "stages: [test, build]"
echo

if [ -z "$svcs" ]; then
  # A child pipeline must have at least one job, or the trigger job fails.
  cat <<'YAML'
nothing-changed:
  stage: test
  image: alpine:3.24
  script:
    - echo "no service changed, nothing to do"
YAML
  exit 0
fi

for svc in $svcs; do
  cat <<YAML
$svc-test:
  stage: test
  image: golang:1.27.4
  script:
    - cd services/$svc
    - go vet ./...
    - go test -race -count=1 ./...

$svc-build:
  stage: build
  needs: [$svc-test]
  image: docker:29.10.0-cli
  services: [docker:29.10.0-dind]
  variables:
    DOCKER_TLS_CERTDIR: /certs
  rules:
    - if: \$CI_COMMIT_BRANCH == \$CI_DEFAULT_BRANCH
  script:
    - echo "\$CI_REGISTRY_PASSWORD" | docker login -u "\$CI_REGISTRY_USER" --password-stdin "\$CI_REGISTRY"
    - docker build -t "\$CI_REGISTRY_IMAGE/$svc:\$CI_COMMIT_SHORT_SHA" services/$svc
    - docker push "\$CI_REGISTRY_IMAGE/$svc:\$CI_COMMIT_SHORT_SHA"

YAML
done
