# Creating a multi-stage Dockerfile for a golang web service

Code for the fenixara.com tutorial: https://fenixara.com/creating-a-multi-stage-dockerfile-for-a-golang-web-service/

# Multi-stage Dockerfile for a Gin + GORM service

Code for https://fenixara.com/creating-a-multi-stage-dockerfile-for-a-golang-web-service/
Tested with go1.27.3 (host), golang:1.27.4-alpine (builder), gcr.io/distroless/static-debian13:nonroot,
postgres:18-alpine, Docker on OrbStack (arm64).

```bash
docker build -t notes:new .
docker network create notes-net
docker run -d --name notes-db --network notes-net -e POSTGRES_USER=notes -e POSTGRES_PASSWORD=notes \
  -v notes-dbdata:/var/lib/postgresql postgres:18-alpine
docker run -d --name notes --network notes-net -p 8091:8080 \
  -e DATABASE_URL="host=notes-db user=notes password=notes dbname=notes sslmode=disable" notes:new
curl -s localhost:8091/healthz
curl -s -X POST localhost:8091/notes -d '{"text":"multi-stage works"}'
curl -s localhost:8091/notes
docker rm -f notes notes-db && docker network rm notes-net && docker volume rm notes-dbdata
```

`original/Dockerfile` is the simplified version discussed in the post (fails: missing go.sum entry);
`original/Dockerfile.step2` fixes the copies and then fails at runtime on Alpine
(`exec ./main: no such file or directory`, glibc binary on musl).

Checks: `gofmt -l .` (no output) and `go vet ./...`.
