#!/usr/bin/env bash
# Usage: ./deploy.sh ./public
set -euo pipefail

SRC=${1:-./public}
BUCKET=$(terraform output -raw bucket_name)
DIST=$(terraform output -raw distribution_id)

# Hashed assets: cache for a year.
aws s3 sync "$SRC" "s3://$BUCKET" --delete \
  --exclude "*.html" \
  --cache-control "public, max-age=31536000, immutable"

# HTML: always check for a new version.
aws s3 sync "$SRC" "s3://$BUCKET" --delete \
  --exclude "*" --include "*.html" \
  --cache-control "public, max-age=0, must-revalidate"

aws cloudfront create-invalidation \
  --distribution-id "$DIST" \
  --paths "/*" \
  --query 'Invalidation.{id: Id, status: Status}' \
  --output table
