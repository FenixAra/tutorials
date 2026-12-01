#!/usr/bin/env bash
# Writes conf/userlist.txt with the SCRAM verifier of the app role.
set -euo pipefail
docker exec "${PG_CONTAINER:-postgres}" psql -U postgres -Atc \
  "SELECT '\"' || rolname || '\" \"' || rolpassword || '\"' FROM pg_authid WHERE rolname = 'app'" \
  > conf/userlist.txt
chmod 600 conf/userlist.txt
