#!/usr/bin/env bash
# Throwaway Postgres 18 primary + streaming replica for the demo.
# DELAY=2s adds recovery_min_apply_delay on the replica to make lag visible.
set -euo pipefail
DELAY="${DELAY:-2s}"

docker network create pgdemo
docker run -d --name pg-primary --network pgdemo -e POSTGRES_PASSWORD=dev \
  -p 127.0.0.1:5433:5432 postgres:18-alpine
until docker exec pg-primary pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do sleep 1; done
docker exec pg-primary sh -c 'echo "host replication all all scram-sha-256" >> "$PGDATA/pg_hba.conf"'
docker exec pg-primary psql -U postgres -c "SELECT pg_reload_conf()"

docker run -d --name pg-replica --network pgdemo -e PGPASSWORD=dev \
  -p 127.0.0.1:5434:5432 --user postgres postgres:18-alpine sh -c "
    pg_basebackup -h pg-primary -U postgres -D /var/lib/postgresql/18/docker -R -X stream --checkpoint=fast &&
    exec postgres -D /var/lib/postgresql/18/docker -c recovery_min_apply_delay=$DELAY"
until docker exec pg-replica pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do sleep 1; done
docker exec pg-primary psql -U postgres -c "SELECT client_addr, state, sync_state FROM pg_stat_replication"

# Cleanup:
#   docker rm -f pg-primary pg-replica && docker network rm pgdemo
