# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.27.4-alpine AS build
WORKDIR /src

# Modules go into a normal layer, so a registry or GHA cache can carry them to a fresh CI runner.
# This step only reruns when go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download

ARG VERSION=dev
# The Go build cache lives in a cache mount: a one-line change only recompiles what changed.
# The source is bind-mounted instead of copied, so it never becomes a layer of its own.
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/shorty ./cmd/shorty

# ---- runtime stage: unchanged from the hardening post ----
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/shorty /shorty
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/shorty", "healthcheck"]
CMD ["/shorty", "serve"]
