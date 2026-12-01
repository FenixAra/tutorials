#!/bin/sh
# Run from the Mac: starts a throwaway busybox pod in namespace $1 and tries each target.
ns=${1:-default}
kubectl -n "$ns" run "nettest-$$" --rm -i --restart=Never --image=busybox:1.37 -- sh -c '
for t in postgres.shorty:5432 redis.shorty:6379 shorty.shorty:80; do
  if nc -z -w 2 ${t%:*} ${t#*:} 2>/dev/null; then echo "$t open"; else echo "$t blocked"; fi
done
if nslookup kubernetes.default.svc.cluster.local >/dev/null 2>&1; then echo "dns ok"; else echo "dns blocked"; fi' 2>/dev/null | grep -E "open|blocked|dns" | awk '!seen[$0]++'
