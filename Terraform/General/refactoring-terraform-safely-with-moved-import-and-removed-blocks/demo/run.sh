#!/bin/bash
# Runs the five stages in one working directory so they share one state file.
# Only local and random providers: nothing leaves this machine.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
WORK="$HERE/work"
rm -rf "$WORK"
mkdir -p "$WORK"
for stage in 1 2 3 4 5; do
  echo "===== stage $stage ====="
  find "$WORK" -maxdepth 1 -name '*.tf' -delete
  rm -rf "$WORK/modules"
  cp -r "$HERE/stages/$stage/." "$WORK/"
  terraform -chdir="$WORK" init -input=false -no-color >/dev/null
  terraform -chdir="$WORK" fmt -check -recursive
  terraform -chdir="$WORK" validate -no-color
  terraform -chdir="$WORK" plan -input=false -no-color -out=stage.tfplan | grep -vE '^\s*$'
  terraform -chdir="$WORK" apply -input=false -no-color stage.tfplan | tail -n 3
  terraform -chdir="$WORK" state list
  ls "$WORK/out"
done
