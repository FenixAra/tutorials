# Running integration tests in CI with Docker Compose

Code for the fenixara.com tutorial: https://fenixara.com/running-integration-tests-in-ci-with-docker-compose/

# DC-5: integration tests in CI with Docker Compose (shorty)

Copy of ../one-compose-yaml-for-dev-test-and-ci-profiles-overrides-and-env-files plus:
- e2e/e2e_test.go (build tag e2e): HTTP tests against the running api (SHORTY_E2E_URL=http://api:8080)
- compose.yaml: tests service runs `go test -count=1 -tags e2e ./...`, depends on api healthy
- compose.ci.yaml: CLICK_FLUSH_INTERVAL 1s for the api
- .github/workflows/integration.yml: build, up --wait api, run --rm tests, logs + artifact on failure, down -v always

Checked 2026-11-19 (Docker 29.8.2, Compose v5.5.0, actionlint clean):
build 11s, up --wait 8.5s, tests 12s (cold module cache). Forced failure (flush 30s) -> run exits 1.
`up --exit-code-from tests` aborts as soon as migrate exits 0, before the tests start (exit 1).
Runs used COMPOSE_PROJECT_NAME=w2a5-dc5, SHORTY_IMAGE=w2a5-shorty:ci. The workflow itself was not run on GitHub.
