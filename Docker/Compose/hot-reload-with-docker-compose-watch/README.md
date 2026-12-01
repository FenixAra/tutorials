# Hot reload with Docker Compose watch

Code for the fenixara.com tutorial: https://fenixara.com/hot-reload-with-docker-compose-watch/

# DC-3: hot reload with Docker Compose watch (shorty)

Copy of ../../../shorty plus:
- Dockerfile: `dev` stage (golang image, source, `go run ./cmd/shorty serve`) and `air` stage (dev + air v1.67.4)
- compose.watch.yaml: develop.watch with sync+restart for cmd/internal/migrations, rebuild for go.mod/go.sum
- compose.air.yaml + .air.toml: bind mount + air, Go build cache in a named volume

  docker compose -f compose.yaml -f compose.watch.yaml watch
  docker compose -f compose.yaml -f compose.air.yaml up

Measured 2026-11-19 on a Mac (OrbStack, Docker 29.8.2, Compose v5.5.0):
sync+restart ~1.4s from save to new response; air ~1.1s; full image rebuild of the distroless image ~9.7s build + ~1.6s start;
go.mod change with the rebuild action ~50s of build steps (module download + compile).
Sync into the distroless prod image fails (read-only rootfs, no rm/stat/mkdir).
Runs used -p w2a5-dc3, SHORTY_IMAGE=w2a5-shorty:dev, API_PORT=58421, PG_PORT=58422.
