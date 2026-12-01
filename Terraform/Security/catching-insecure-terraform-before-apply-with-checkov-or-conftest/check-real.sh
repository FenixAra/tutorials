#!/bin/bash
# Same as check.sh but with a normal plan against a real account (as shown in the post).
set -uo pipefail
cd "$(dirname "$0")"
terraform plan -input=false -out=tfplan "$@" >/dev/null || exit 1
terraform show -json tfplan > tfplan.json
rc=0
conftest test tfplan.json -p policy || rc=1
checkov -f tfplan.json --framework terraform_plan \
  --external-checks-dir checkov_policies --compact --quiet \
  --repo-root-for-plan-enrichment . || rc=1
exit $rc
