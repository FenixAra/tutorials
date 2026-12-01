#!/usr/bin/env bash
# Usage: IMAGE=ghcr.io/owner/shorty@sha256:... KUBECONFIG_DATA=<base64 kubeconfig> ./scripts/deploy.sh <namespace>
set -euo pipefail

ns="${1:?namespace required}"
: "${IMAGE:?IMAGE required}"
: "${KUBECONFIG_DATA:?KUBECONFIG_DATA required}"

export KUBECONFIG="$(mktemp)"
trap 'rm -f "$KUBECONFIG"' EXIT
echo "$KUBECONFIG_DATA" | base64 -d > "$KUBECONFIG"

kubectl -n "$ns" set image deploy/shorty shorty="$IMAGE"
if ! kubectl -n "$ns" rollout status deploy/shorty --timeout=180s; then
  echo "rollout failed, rolling back" >&2
  kubectl -n "$ns" rollout undo deploy/shorty
  exit 1
fi
