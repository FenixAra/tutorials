#!/bin/bash
# Produces tfplan.json without any AWS account (see offline_override.tf).
set -euo pipefail
cd "$(dirname "$0")"
env -u AWS_PROFILE -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN \
  AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null AWS_EC2_METADATA_DISABLED=true \
  terraform plan -input=false -refresh=false -out=tfplan -no-color "$@"
terraform show -json tfplan > tfplan.json
