# syntax=docker/dockerfile:1

# ---- build stage: full Go toolchain, thrown away at the end ----
# Runs on the builder's own platform and cross-compiles, so an arm64 image
# doesn't need QEMU to run the Go compiler.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS build
WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
ARG TARGETOS TARGETARCH
# CGO_ENABLED=0 gives a static binary that needs no libc, so it runs on distroless/static.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/shorty ./cmd/shorty

# ---- runtime stage: no shell, no package manager, non-root ----
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/shorty /shorty
# nonroot is uid 65532 in distroless; numeric so Kubernetes runAsNonRoot can check it.
USER 65532:65532
EXPOSE 8080
# No curl in distroless, so the binary checks itself.
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/shorty", "healthcheck"]
# CMD and no ENTRYPOINT: ECS, Kubernetes and compose can swap in "/shorty migrate up".
CMD ["/shorty", "serve"]
