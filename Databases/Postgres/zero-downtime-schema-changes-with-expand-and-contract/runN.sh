#!/usr/bin/env bash
# runN.sh <db> <session1.sql> [session2.sql ...]: runs psql sessions at the same
# time in the container and prints each session's output.
set -euo pipefail
C=pg18
DB=$1; shift
OUT=$(mktemp -d)
i=0
for f in "$@"; do
  i=$((i+1))
  docker cp "$f" "$C:/tmp/s$i.sql" >/dev/null
  docker exec "$C" psql -U postgres -d "$DB" -e -f "/tmp/s$i.sql" > "$OUT/$i.txt" 2>&1 &
done
wait
i=0
for f in "$@"; do i=$((i+1)); echo "===== $(basename "$f")"; cat "$OUT/$i.txt"; done
rm -rf "$OUT"
