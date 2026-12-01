# syntax=docker/dockerfile:1

# The build stage always runs on the builder's own CPU ($BUILDPLATFORM)
# and cross-compiles for each target. Nothing is emulated.
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/shorty ./cmd/shorty

# The runtime stage is picked per target platform. It has no RUN, so it needs no emulation either.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/shorty /shorty
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/shorty", "healthcheck"]
CMD ["/shorty", "serve"]
