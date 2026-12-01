#!/bin/sh
# What I ran on my Mac (Docker 29.8.2 / OrbStack) to try each approach without GitLab.
# A local registry:3 stands in for the GitLab container registry. Names use the w2b2- prefix.
set -eu
SHORTY=$(cd "$(dirname "$0")/../../../shorty" && pwd)
docker network create w2b2-net
docker volume create w2b2-certs
docker run -d --rm --name w2b2-registry --network w2b2-net --network-alias registry registry:3

# 1. DinD: privileged service + client with TLS certs from the shared volume.
docker run -d --rm --privileged --name w2b2-dind --network w2b2-net --network-alias docker \
  -e DOCKER_TLS_CERTDIR=/certs -v w2b2-certs:/certs/client \
  docker:29.10.0-dind --insecure-registry registry:5000
sleep 8
docker run --rm --name w2b2-dind-job --network w2b2-net \
  -e DOCKER_TLS_CERTDIR=/certs -v w2b2-certs:/certs/client:ro -v "$SHORTY":/src:ro -w /src \
  --entrypoint docker-entrypoint.sh docker:29.10.0-dind \
  docker buildx build \
    --cache-from type=registry,ref=registry:5000/shorty:buildcache \
    --cache-to type=registry,ref=registry:5000/shorty:buildcache,mode=max \
    -t registry:5000/shorty:dind --push .
docker rm -f w2b2-dind

# 2. Buildah: unprivileged, needs seccomp unconfined and /dev/fuse.
docker run --rm --name w2b2-buildah --network w2b2-net \
  --security-opt seccomp=unconfined --device /dev/fuse \
  -e STORAGE_DRIVER=vfs -e BUILDAH_FORMAT=docker -v "$SHORTY":/src:ro \
  quay.io/buildah/stable:v1.46.1 sh -c '
    cp -r /src /build && cd /build &&
    buildah build -t registry:5000/shorty:buildah . &&
    buildah push --tls-verify=false registry:5000/shorty:buildah'

# 3. BuildKit rootless: uid 1000, needs seccomp unconfined.
docker run --rm --name w2b2-buildkit --network w2b2-net --security-opt seccomp=unconfined \
  -e BUILDKITD_FLAGS=--oci-worker-no-process-sandbox -v "$SHORTY":/src:ro -w /src \
  --entrypoint buildctl-daemonless.sh moby/buildkit:v0.35.0-rootless \
  build --frontend dockerfile.v0 --local context=. --local dockerfile=. \
  --output type=image,name=registry:5000/shorty:buildkit,push=true,registry.insecure=true

docker exec w2b2-registry wget -qO- http://localhost:5000/v2/shorty/tags/list; echo
docker rm -f w2b2-registry
docker volume rm w2b2-certs
docker network rm w2b2-net
