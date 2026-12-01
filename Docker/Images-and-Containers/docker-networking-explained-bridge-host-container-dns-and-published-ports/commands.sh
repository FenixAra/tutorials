#!/usr/bin/env bash
# Every command from the DK-5 post, in order. Run one block at a time.
# Ran 2026-11-19 on Docker 29.8.2 with OrbStack (linux/arm64) on macOS; names were prefixed w2b3- on the
# shared machine. Needs shorty:dev built from ../../../shorty (docker build -t shorty:dev ../../../shorty).
set -u

# default bridge: no DNS between containers
docker run -d --rm --name redis1 redis:8-alpine
docker run --rm redis:8-alpine redis-cli -h redis1 ping                 # Name does not resolve
docker inspect redis1 --format '{{range $k,$v := .NetworkSettings.Networks}}{{$k}} {{$v.IPAddress}}{{end}}'
docker run --rm redis:8-alpine redis-cli -h "$(docker inspect redis1 --format '{{.NetworkSettings.Networks.bridge.IPAddress}}')" ping
docker rm -f redis1

# user-defined network: DNS by container name
docker network create shorty-net
docker run -d --rm --name redis --network shorty-net redis:8-alpine
docker run --rm --network shorty-net redis:8-alpine sh -c 'redis-cli -h redis ping; getent hosts redis; grep -v "^#" /etc/resolv.conf; redis-cli -h localhost ping'

# sharing a network namespace: localhost works
docker run --rm --network container:redis redis:8-alpine redis-cli -h localhost ping

# shorty on the network, published on 127.0.0.1 only
docker run -d --rm --name pg --network shorty-net --network-alias postgres \
  -e POSTGRES_USER=shorty -e POSTGRES_PASSWORD=shorty -e POSTGRES_DB=shorty \
  -v shorty-pgdata:/var/lib/postgresql postgres:18-alpine
sleep 5
docker run --rm --network shorty-net -e DATABASE_URL='postgres://shorty:shorty@postgres:5432/shorty?sslmode=disable' shorty:dev /shorty migrate up
docker run -d --rm --name api --network shorty-net -p 127.0.0.1:18080:8080 \
  -e DATABASE_URL='postgres://shorty:shorty@postgres:5432/shorty?sslmode=disable' \
  -e REDIS_URL='redis://redis:6379/0' -e BASE_URL=http://localhost:18080 shorty:dev
sleep 2
docker port api
curl -s 127.0.0.1:18080/readyz

# from another container: localhost vs host.docker.internal
docker run --rm redis:8-alpine sh -c 'wget -qO- -T 3 http://localhost:18080/healthz; wget -qO- -T 3 http://host.docker.internal:18080/healthz'

# a service on the Mac bound to 127.0.0.1
python3 -m http.server 18999 --bind 127.0.0.1 & HTTP_PID=$!
sleep 1
docker run --rm redis:8-alpine wget -qO- -T 3 http://host.docker.internal:18999/
docker run --rm --add-host=host.docker.internal:host-gateway redis:8-alpine wget -qO- -T 3 http://host.docker.internal:18999/
kill $HTTP_PID

# host network
docker run -d --rm --name hostnet --network host redis:8-alpine redis-server --port 16390
sleep 2
(printf 'PING\r\n'; sleep 1) | nc -w 2 127.0.0.1 16390
docker rm -f hostnet

# clean up
docker rm -f api pg redis
docker network rm shorty-net
docker volume rm shorty-pgdata
