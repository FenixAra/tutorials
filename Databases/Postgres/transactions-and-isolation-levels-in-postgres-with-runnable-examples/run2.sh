#!/usr/bin/env bash
# run2.sh <setup.sql> <a.sql> <b.sql>: runs two psql sessions at the same time
# in the container. The scripts use pg_sleep to line up their steps.
set -euo pipefail
C=pg18
OUT=$(mktemp -d)
for f in "$@"; do docker cp "$f" "$C:/tmp/$(basename "$f")" >/dev/null; done
docker exec "$C" psql -q -U postgres -d shorty -f "/tmp/$(basename "$1")"
docker exec "$C" psql -U postgres -d shorty -e -v ON_ERROR_STOP=0 -f "/tmp/$(basename "$2")" > "$OUT/a.txt" 2>&1 &
docker exec "$C" psql -U postgres -d shorty -e -v ON_ERROR_STOP=0 -f "/tmp/$(basename "$3")" > "$OUT/b.txt" 2>&1 &
wait
echo "===== session A"; cat "$OUT/a.txt"
echo "===== session B"; cat "$OUT/b.txt"
