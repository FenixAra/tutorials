# One compose.yaml for dev, test and CI: profiles, overrides and env files

Code for the fenixara.com tutorial: https://fenixara.com/one-compose-yaml-for-dev-test-and-ci-profiles-overrides-and-env-files/

# DC-4: one compose.yaml for dev, test and CI (shorty)

Copy of ../../../shorty with the compose setup split into:
- compose.yaml           shared base (no published ports, LOG_LEVEL ${LOG_LEVEL:-info}, image ${SHORTY_IMAGE:-shorty:dev})
                         profiles: seed (seed), tools (psql), test (tests: go test ./... in golang:1.27.4-alpine)
- compose.override.yaml  dev only, auto-loaded: ports, debug logs, 2s click flush
- compose.ci.yaml        CI: restart "no" on the api
- .env.example -> .env   dev interpolation values (COMPOSE_PROFILES=seed)
- ci.env                 CI interpolation values, used with --env-file (then .env is not read)
- api.env.example        optional env_file for the api container (required: false)

Dev:  cp .env.example .env && docker compose up -d && docker compose run --rm psql
CI:   docker compose --env-file ci.env -f compose.yaml -f compose.ci.yaml up -d --wait api
      docker compose --env-file ci.env -f compose.yaml -f compose.ci.yaml run --rm tests
      docker compose --env-file ci.env -f compose.yaml -f compose.ci.yaml --profile '*' down -v

Checked 2026-11-19 (Docker 29.8.2, Compose v5.5.0): up --wait exits 1 when an un-depended one-shot (seed, psql) exits;
down -v without the profile leaves the tests volumes; ports from override files are appended (use !override / !reset).
Runs used -p w2a5-dc4, SHORTY_IMAGE=w2a5-shorty:dev, API_PORT=58431, PG_PORT=58432.
