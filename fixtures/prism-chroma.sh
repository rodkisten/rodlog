#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
bin="${RODLOG_BIN:-rodlog}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
bash "$root/prism-kitchen-sink.sh" > "$tmp/input"
# Keep the matrix reproducible when redirected; avoid physical terminal wrapping
# during interactive previews, even though rodlog stdout is piped through tee.
terminal_columns=0
if [[ -t 1 ]]; then
 terminal_size="$(stty size < /dev/tty 2>/dev/null || true)"
 terminal_columns="${terminal_size##* }"
 [[ "$terminal_columns" =~ ^[0-9]+$ ]] || terminal_columns=0
fi
for requested in 24 44 80 120; do
 width="$requested"
 if (( terminal_columns >= 24 && width > terminal_columns )); then
  width="$terminal_columns"
 fi
 printf '\n=== Requested: %s columns ===\n' "$requested"
 printf '\n=== Chroma / %s columns ===\n' "$width"
 "$bin" --mode=transform --color=always --detail=compact --card-width="$width" < "$tmp/input" | tee "$tmp/output"
 for origin in DOCKER PNPM RUST PYTHON VITEST NODE; do
  grep -q "$origin" "$tmp/output" || { printf 'Missing origin: %s\n' "$origin" >&2; exit 1; }
 done
done
"$bin" --mode=raw --color=never < "$tmp/input" > "$tmp/raw"
cmp "$tmp/input" "$tmp/raw"
printf '\nPASS Chroma raw integrity\n'
RODLOG_BIN="$bin" bash "$root/prism-execution.sh"
