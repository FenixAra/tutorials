# Backups and point-in-time recovery for self-hosted Postgres with pgBackRest

Code for the fenixara.com tutorial: https://fenixara.com/backups-and-point-in-time-recovery-for-self-hosted-postgres-with-pgbackrest/

Checked 2026-11-19: postgres:18 (18.7) + pgbackrest 2.60.1 from PGDG apt, versitygw v1.11.0 as local S3.
  docker build -t blogtut-pgbr:18 . && ./run-drill.sh   (generates a self-signed s3.crt/s3.key)
Result: full 23MB->2.7MB, incr 18.6KB, PITR to timestamp restored 1501 rows incl. last row before DELETE.
