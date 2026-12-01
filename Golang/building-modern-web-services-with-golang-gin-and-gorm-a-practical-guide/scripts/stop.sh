#!/bin/sh
# Stops the API started by scripts/start.sh.
cd "$(dirname "$0")/.."
[ -f server.pid ] && kill "$(cat server.pid)" 2>/dev/null
rm -f server.pid
exit 0
