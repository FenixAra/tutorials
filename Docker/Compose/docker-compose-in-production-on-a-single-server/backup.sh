#!/bin/bash
# Nightly dump of the shorty database. Run from the compose directory.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p backups
ts=$(date -u +%Y-%m-%dT%H%M%SZ)
out="backups/shorty-$ts.dump"

# -Fc: custom format, compressed, restorable with pg_restore. -T: no TTY, or the binary output gets mangled.
docker compose exec -T postgres pg_dump -U shorty -d shorty -Fc > "$out.tmp"
mv "$out.tmp" "$out"

# A dump that pg_restore can't list is not a backup.
docker compose exec -T postgres pg_restore --list < "$out" > /dev/null
echo "backup ok: $out ($(du -h "$out" | cut -f1))"

# Keep 14 days locally. Copy them off the box too (S3, another server).
find backups -name 'shorty-*.dump' -mtime +14 -delete
