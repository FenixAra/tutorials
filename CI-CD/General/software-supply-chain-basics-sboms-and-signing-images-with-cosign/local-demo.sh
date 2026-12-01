#!/usr/bin/env bash
# What I ran on my Mac for this post. No Docker daemon, no public registry, nothing uploaded to Rekor.
# Tools: go install github.com/anchore/syft/cmd/syft@v1.57.2
#        go install github.com/sigstore/cosign/v3/cmd/cosign@v3.1.4
#        go install github.com/google/go-containerregistry/cmd/{crane,registry}@v0.22.1
# Start the throwaway in-memory registry in another terminal first:  registry -port 5323
set -euo pipefail
R=localhost:5323/shorty
SHA=$(git -C "${SHORTY_DIR:?set SHORTY_DIR to a git checkout of shorty}" rev-parse HEAD)

# 1. image without Docker: static binary on top of distroless
mkdir -p img/root
(cd "$SHORTY_DIR" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath \
  -ldflags "-s -w -X main.version=$SHA" -o "$OLDPWD/img/root/shorty" ./cmd/shorty)
tar -C img/root -cf img/layer.tar shorty
crane append --platform linux/arm64 --base gcr.io/distroless/static-debian13:nonroot -f img/layer.tar -t "$R:tmp"
crane mutate "$R:tmp" --cmd /shorty,serve --user 65532:65532 --exposed-ports 8080 -t "$R:$SHA"
DIGEST=$(crane digest "$R:$SHA")
IMG="$R@$DIGEST"

# 2. SBOM
syft scan "registry:$IMG" -o spdx-json=shorty.spdx.json -o syft-table

# 3. sign + attest with a local key, no transparency log
COSIGN_PASSWORD=demo cosign generate-key-pair
COSIGN_PASSWORD=demo cosign sign --key cosign.key --use-signing-config=false --tlog-upload=false --yes "$IMG"
COSIGN_PASSWORD=demo cosign attest --key cosign.key --use-signing-config=false --tlog-upload=false --yes \
  --type spdxjson --predicate shorty.spdx.json "$IMG"
cosign tree "$IMG"

# 4. verify
cosign verify --key cosign.pub --insecure-ignore-tlog=true "$IMG"
cosign verify-attestation --key cosign.pub --insecure-ignore-tlog=true --type spdxjson "$IMG" > /dev/null

# 5. keyless verify of a real public image (read only)
cosign verify gcr.io/distroless/static-debian13:nonroot \
  --certificate-oidc-issuer https://accounts.google.com \
  --certificate-identity keyless@distroless.iam.gserviceaccount.com > /dev/null
