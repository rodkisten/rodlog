# Explicit command tracing for Bash scripts.
# Source this file before using section and run.

section() {
  if command -v rodlog_context >/dev/null 2>&1; then
    rodlog_context
  fi
  printf '\n=== %s ===\n' "$*"
}

run() {
  local status=0
  local arg

  printf '$'

  for arg in "$@"; do
    printf ' %q' "$arg"
  done

  printf '\n'

  local started finished elapsed

  started=$(date +%s%N)

  "$@" || status=$?

  finished=$(date +%s%N)

  elapsed=$((finished - started))

  if (( elapsed < 0 )); then
    elapsed=0
  fi

  printf 'RODLOG DURATION NS: %s\n' "$elapsed"

  printf 'EXIT CODE: %d\n' "$status"

  return "$status"
}
