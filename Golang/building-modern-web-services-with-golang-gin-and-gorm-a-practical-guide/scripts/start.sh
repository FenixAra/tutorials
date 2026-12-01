#!/bin/sh
# Starts the API in the background on a fresh database (used to record the video).
#   scripts/start.sh [port]      then  scripts/stop.sh
set -e
cd "$(dirname "$0")/.."
PORT=${1:-8080}
go build -o bin/api ./cmd/api
rm -f demo.db
ADDR=":$PORT" DB_PATH=demo.db nohup ./bin/api > server.log 2>&1 < /dev/null &
echo $! > server.pid
for i in $(seq 100); do
  curl -s "localhost:$PORT/healthz" > /dev/null && exit 0
  sleep 0.1
done
echo "server did not start" >&2; cat server.log >&2; exit 1
