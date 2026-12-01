#!/bin/bash
# deploy.sh ghcr.io/example/shorty:1.4.3  - switch the api to a new image tag.
set -euo pipefail
cd "$(dirname "$0")"
new="${1:?usage: deploy.sh IMAGE:TAG}"

old=$(grep '^SHORTY_IMAGE=' .env | cut -d= -f2-)
echo "deploying $new (was $old)"
sed -i "s|^SHORTY_IMAGE=.*|SHORTY_IMAGE=$new|" .env

docker compose pull migrate api
# Recreates the api; migrate runs again first because the api depends on it.
docker compose up -d --wait --wait-timeout 120 api
echo "deployed $new. Roll back with: $0 $old"
