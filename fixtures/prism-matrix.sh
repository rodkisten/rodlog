#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
bin="${RODLOG_BIN:-rodlog}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
bash "$root/prism-kitchen-sink.sh" > "$tmp/input"
for width in 24 44 80 120; do
  for detail in compact verbose; do
    printf '\n=== Prism: %s columns / %s ===\n' "$width" "$detail"
    "$bin" --mode=transform --detail="$detail" --color=always --card-width="$width" < "$tmp/input"
  done
done
printf '\n=== No color ===\n'
"$bin" --mode=transform --detail=compact --color=never --card-width=44 < "$tmp/input"
printf '\n=== Raw integrity ===\n'
"$bin" --mode=raw --color=never < "$tmp/input" > "$tmp/raw"
cmp "$tmp/input" "$tmp/raw"
printf 'PASS Raw output byte-for-byte\n'
printf '\n=== GitHub Actions groups ===\n'
GITHUB_ACTIONS=true "$bin" --mode=transform --detail=compact --color=always --card-width=44 < "$tmp/input"
printf '\n=== Execution status ===\n'
RODLOG_BIN="$bin" bash "$root/prism-execution.sh"
