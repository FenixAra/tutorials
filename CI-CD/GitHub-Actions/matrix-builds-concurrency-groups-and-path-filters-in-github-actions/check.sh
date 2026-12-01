# the run: block of the ci-ok job, for testing on a laptop
echo "results: $RESULTS"
for r in $RESULTS; do
  case "$r" in
    success|skipped) ;;
    *) echo "a job ended with: $r"; exit 1 ;;
  esac
done
