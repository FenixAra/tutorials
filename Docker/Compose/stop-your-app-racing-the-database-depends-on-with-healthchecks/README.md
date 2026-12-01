# Stop your app racing the database: depends_on with healthchecks

Code for the fenixara.com tutorial: https://fenixara.com/stop-your-app-racing-the-database-depends-on-with-healthchecks/

# DC-2: depends_on with healthchecks (shorty)

Copy of ../../../shorty with:
- compose.yaml: pg_isready uses -h 127.0.0.1 (TCP) so it is not fooled by the init-time server; image name from ${SHORTY_IMAGE:-shorty:dev}
- compose.naive.yaml: the "before" file, short-form depends_on, no healthchecks
- compose.slowinit.yaml + initdb/01-slow.sh: makes the first-boot init 8s slower to expose the socket-only pg_isready false positive

Checked 2026-11-19, Docker 29.8.2, Compose v5.5.0, postgres:18-alpine (18.7), redis:8-alpine.
Runs: -p w2a5-dc2, SHORTY_IMAGE=w2a5-shorty:dev, API_PORT=58411 PG_PORT=58412.
