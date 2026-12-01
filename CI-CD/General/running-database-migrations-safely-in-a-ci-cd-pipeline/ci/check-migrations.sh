#!/usr/bin/env bash
# Pull request checks for goose migrations in migrations/.
# Needs: git history of the base branch, goose, psql, DATABASE_URL pointing at a throwaway database.
set -euo pipefail
: "${DATABASE_URL:?set DATABASE_URL to a throwaway database}"
BASE=${BASE_REF:-origin/main}
DIR=migrations

q() {
  if [ -n "${PSQL_CMD:-}" ]; then $PSQL_CMD -tAc "$1"; else psql "$DATABASE_URL" -tAc "$1"; fi
}

echo "1. migrations that are already on $BASE must not change"
changed=$(git diff --name-only --diff-filter=DMR "$BASE"...HEAD -- "$DIR")
if [ -n "$changed" ]; then
  echo "edited or deleted migrations (add a new one instead):"; echo "$changed"; exit 1
fi

echo "2. new migrations must sort after the newest one on $BASE"
last=$(git ls-tree --name-only "$BASE" "$DIR/" | grep -E '\.sql$' | xargs -n1 basename | sort | tail -1)
for f in $(git diff --name-only --diff-filter=A "$BASE"...HEAD -- "$DIR" | grep -E '\.sql$' || true); do
  if [[ "$(basename "$f")" < "$last" ]]; then
    echo "$f sorts before $last, renumber it"; exit 1
  fi
done

echo "3. up, all the way down, up again"
goose -dir "$DIR" postgres "$DATABASE_URL" up
goose -dir "$DIR" postgres "$DATABASE_URL" reset
goose -dir "$DIR" postgres "$DATABASE_URL" up

echo "4. no INVALID indexes left behind"
bad=$(q "SELECT string_agg(indexrelid::regclass::text, ', ') FROM pg_index WHERE NOT indisvalid")
if [ -n "$bad" ]; then echo "invalid indexes: $bad"; exit 1; fi
echo "migrations ok"
