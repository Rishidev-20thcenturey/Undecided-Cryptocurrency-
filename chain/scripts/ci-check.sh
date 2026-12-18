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
diagnostic=$(
  {
    head -n 10 "$log_file"
    grep -Ei '(^|: )(error|panic|fatal)|FAIL|failed|timed out|invalid|unknown' "$log_file" | head -n 12 || true
    tail -n 12 "$log_file"
  } | awk '!seen[$0]++' | head -n 28
)
diagnostic=${diagnostic//'%'/'%25'}
diagnostic=${diagnostic//$'\r'/'%0D'}
diagnostic=${diagnostic//$'\n'/'%0A'}
printf '::error::%s\n' "$diagnostic"
exit "$status"
