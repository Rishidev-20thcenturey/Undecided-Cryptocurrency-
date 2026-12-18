#!/usr/bin/env bash
set -Eeuo pipefail

label=${1:?usage: ci-check.sh LABEL COMMAND [ARGS...]}
shift
log_file=$(mktemp)
cleanup() { rm -f "$log_file"; }
trap cleanup EXIT

if "$@" >"$log_file" 2>&1; then
  cat "$log_file"
  exit 0
else
  status=$?
fi
cat "$log_file" >&2
if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
  {
    printf '### %s failed\n\n```text\n' "$label"
    tail -n 100 "$log_file"
    printf '\n```\n'
  } >>"$GITHUB_STEP_SUMMARY"
fi
while IFS= read -r line; do
  escaped=${line//'%'/'%25'}
  escaped=${escaped//$'\r'/'%0D'}
  printf '::error::%s\n' "$escaped"
done < <(tail -n 30 "$log_file")
exit "$status"
