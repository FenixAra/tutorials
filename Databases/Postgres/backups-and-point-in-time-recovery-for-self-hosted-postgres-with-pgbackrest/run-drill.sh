#!/bin/bash
# Full local drill: postgres 18 + pgBackRest -> S3 stand-in, full + incr backup, PITR restore into a scratch container.
set -euo pipefail
cd "$(dirname "$0")"
P=pgbrtut
cleanup() {
  docker rm -f $P-s3 $P-db $P-restore >/dev/null 2>&1 || true
  docker volume rm $P-s3data $P-pgdata $P-restoredata >/dev/null 2>&1 || true
  docker network rm $P-net >/dev/null 2>&1 || true
}
trap cleanup EXIT
cleanup

[ -f s3.crt ] || openssl req -x509 -newkey rsa:2048 -nodes -days 7 -subj /CN=s3local -keyout s3.key -out s3.crt 2>/dev/null
docker network create $P-net >/dev/null
docker volume create $P-s3data >/dev/null
docker run --rm -v $P-s3data:/data --entrypoint sh postgres:18 -c 'mkdir -p /data/root/my-pg-backups /data/meta'
docker run -d --name $P-s3 --network $P-net --network-alias s3local \
  -v $P-s3data:/data -v "$PWD/s3.crt:/certs/s3.crt:ro" -v "$PWD/s3.key:/certs/s3.key:ro" \
  versity/versitygw:latest --access localkey --secret localsecret12345 --cert /certs/s3.crt --key /certs/s3.key \
  posix --sidecar /data/meta /data/root >/dev/null

docker run -d --name $P-db --network $P-net -e POSTGRES_PASSWORD=secret \
  -v $P-pgdata:/var/lib/postgresql -v "$PWD/pgbackrest.local.conf:/etc/pgbackrest/pgbackrest.conf:ro" \
  blogtut-pgbr:18 -c archive_mode=on -c "archive_command=pgbackrest --stanza=main archive-push %p" \
  -c archive_timeout=60 >/dev/null
until docker exec $P-db pg_isready -U postgres -h 127.0.0.1 -q; do sleep 1; done
sleep 2

pg() { docker exec -u postgres $P-db psql -X -q -At -c "$1"; }
br() { docker exec -u postgres $P-db pgbackrest --stanza=main "$@"; }

br stanza-create
br check
pg "CREATE TABLE orders (id bigint generated always as identity primary key, item text, created_at timestamptz default now())"
pg "INSERT INTO orders (item) SELECT 'item-' || g FROM generate_series(1, 1000) g"
br --type=full backup
pg "INSERT INTO orders (item) SELECT 'late-' || g FROM generate_series(1, 500) g"
br --type=incr backup
pg "INSERT INTO orders (item) VALUES ('the last good order')"
sleep 1
TARGET=$(pg "SELECT now()")
echo "restore target: $TARGET"
sleep 1
pg "DELETE FROM orders"
echo "rows after the accident: $(pg 'SELECT count(*) FROM orders')"
pg "SELECT pg_switch_wal()" >/dev/null
sleep 3
br check
br info

docker volume create $P-restoredata >/dev/null
docker run --rm --network $P-net -u postgres -v $P-restoredata:/var/lib/postgresql \
  -v "$PWD/pgbackrest.local.conf:/etc/pgbackrest/pgbackrest.conf:ro" \
  blogtut-pgbr:18 pgbackrest --stanza=main --type=time "--target=$TARGET" \
  --target-action=promote --archive-mode=off restore
docker run -d --name $P-restore --network $P-net -e POSTGRES_PASSWORD=secret \
  -v $P-restoredata:/var/lib/postgresql -v "$PWD/pgbackrest.local.conf:/etc/pgbackrest/pgbackrest.conf:ro" \
  blogtut-pgbr:18 >/dev/null
for i in $(seq 1 60); do
  docker exec $P-restore psql -U postgres -At -c "SELECT pg_is_in_recovery()" 2>/dev/null | grep -q f && break
  sleep 1
done
docker exec $P-restore psql -U postgres -X -At -c "SELECT count(*), max(id), (SELECT item FROM orders ORDER BY id DESC LIMIT 1) FROM orders"
docker logs $P-restore 2>&1 | grep -E "recovery stopping|selected new timeline|starting point-in-time|archive recovery complete" || true
