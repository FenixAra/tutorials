#!/usr/bin/env bash
# Every command from the DK-1 post, in order. Run one block at a time.
# Ran 2026-11-19 on Docker 29.8.2 (OrbStack, linux/arm64), names prefixed w2b3- on the shared machine.
set -euo pipefail

# 1. first container
docker run --rm debian:trixie-slim sh -c 'echo "hello from $(hostname)"; head -2 /etc/os-release'

# 2. postgres with a named volume
docker run -d --name pg -e POSTGRES_PASSWORD=devonly -v pgdata:/var/lib/postgresql postgres:18-alpine
docker ps
docker logs --tail 3 pg
docker exec pg psql -U postgres -c "CREATE TABLE notes (body text)" -c "INSERT INTO notes VALUES ('written before rm')"
docker rm -f pg
docker run -d --name pg2 -e POSTGRES_PASSWORD=devonly -v pgdata:/var/lib/postgresql postgres:18-alpine
sleep 3
docker exec pg2 psql -U postgres -c "SELECT * FROM notes"
docker volume inspect pgdata --format '{{.Driver}} {{.Mountpoint}}'
docker rm -f pg2 && docker volume rm pgdata

# 3. bind mount, read-only (run from the shorty folder)
docker run --rm -v "$PWD/seed:/seed:ro" debian:trixie-slim sh -c 'ls -l /seed; touch /seed/x' || true

# 4. build shorty and look at its layers (from the shorty folder)
docker build -t shorty:dev .
docker history shorty:dev
docker image inspect shorty:dev --format '{{len .RootFS.Layers}} layers'

# 5. a deleted file still costs (from ./layers)
docker build -t layers:demo layers/
docker history layers:demo
docker run --rm layers:demo ls /big.bin || true

# 6. tag and push to a local registry
docker run -d --rm --name registry -p 127.0.0.1:5077:5000 -v registry-data:/var/lib/registry registry:3
docker tag shorty:dev localhost:5077/shorty:0.1.0
docker push localhost:5077/shorty:0.1.0
curl -s 127.0.0.1:5077/v2/_catalog
curl -s 127.0.0.1:5077/v2/shorty/tags/list
docker rm -f registry && docker volume rm registry-data
