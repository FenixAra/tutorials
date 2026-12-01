#!/bin/bash
# Plan, convert to JSON, then run both scanners. Fails if either finds a problem.
set -uo pipefail
cd "$(dirname "$0")"
./plan.sh "$@" >/dev/null || exit 1
rc=0
conftest test tfplan.json -p policy || rc=1
checkov -f tfplan.json --framework terraform_plan \
  --external-checks-dir checkov_policies --compact --quiet --repo-root-for-plan-enrichment . || rc=1
exit $rc
