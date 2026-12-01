# Docker Compose in production on a single server

Code for the fenixara.com tutorial: https://fenixara.com/docker-compose-in-production-on-a-single-server/

# DC-6: Docker Compose in production on a single server (shorty)

- compose.yaml   Caddy (TLS) -> api -> Postgres + Redis; restart policies, json-file log rotation anchor,
                 healthchecks, stop_grace_period 30s, memory limit, required vars with ${VAR:?}
- Caddyfile      {$SITE_ADDRESS}, reverse_proxy api:8080 with lb_try_duration 15s (holds requests during a recreate)
- .env.example   SITE_ADDRESS, SHORTY_IMAGE, POSTGRES_PASSWORD (copy to .env, chmod 600)
- backup.sh      pg_dump -Fc via docker compose exec -T, checked with pg_restore --list, 14 day local retention
- deploy.sh      set the tag in .env, pull, up -d --wait api (NOT run: needs a registry image)
- shorty.service systemd oneshot unit like the author's ghost.service (NOT run: no systemd on the Mac)

Checked 2026-11-19 locally (OrbStack, Docker 29.8.2, Compose v5.5.0, caddy:2.10-alpine) with
SITE_ADDRESS=localhost HTTPS_PORT=58443 HTTP_PORT=58441, -p w2a5-dc6:
- recreate api under ~100 req/s sequential load: without lb_try 2 x 502 of ~1,560; with lb_try 0 errors (two runs), slowest 0.26s;
  up -d --force-recreate api (with deps, migrate reruns) 0 errors, slowest 1.55s
- sed -i on the bind-mounted Caddyfile -> caddy reload "no such file" (single-file bind mount points at the old inode); restart fixed it
- backup.sh + pg_restore into a throwaway postgres: restored rows OK
