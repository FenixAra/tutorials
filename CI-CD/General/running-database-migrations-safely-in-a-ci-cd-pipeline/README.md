# Running database migrations safely in a CI/CD pipeline

Code for the fenixara.com tutorial: https://fenixara.com/running-database-migrations-safely-in-a-ci-cd-pipeline/

# Running database migrations safely in a CI/CD pipeline (code for the post)

Builds on shorty/ at the root of this repo. Checked 2026-11-19 with Go 1.27.3, goose v3.30.1, Postgres 18.7 (postgres:18-alpine).

- migrations/00002..00004: copy into shorty/migrations (00003 is the fixed NOT VALID version, 00004 the fixed
  DROP-then-CREATE CONCURRENTLY version).
- shorty-migrate-lock.patch: adds goose.WithSessionLocker (pg advisory lock) to `shorty migrate`.
- ci/check-migrations.sh: PR checks (no edits to merged migrations, ordering, up/reset/up, no INVALID indexes).
  Local run: PSQL_CMD="docker exec -i <pg container> psql -U shorty -d shorty_ci" BASE_REF=main ./ci/check-migrations.sh
- .github/workflows: migrations-pr.yml and deploy.yml (build -> migrate -> deploy). Lint with
  `actionlint -config-file .github/actionlint.yaml .github/workflows/*.yml`.
