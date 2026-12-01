# syntax=docker/dockerfile:1
# shorty's Dockerfile with one extra stage, "debug", for ECS Exec.
#   docker build -t shorty:main .                      -> distroless (default, last stage)
#   docker build --target debug -t shorty:main-debug . -> debian slim with sh, cat, script

FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/shorty ./cmd/shorty

# ---- debug: same binary, but with a shell for ECS Exec ----
FROM debian:trixie-slim AS debug
COPY --from=build /out/shorty /shorty
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/shorty", "healthcheck"]
CMD ["/shorty", "serve"]

# ---- runtime: no shell, no package manager, non-root (the default target) ----
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/shorty /shorty
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/shorty", "healthcheck"]
CMD ["/shorty", "serve"]
