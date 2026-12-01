# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.27.4-alpine AS build
WORKDIR /src

# dependencies first, so this layer is cached until go.mod or go.sum change
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/notes .

# ---- runtime stage ----
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/notes /notes
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/notes"]
