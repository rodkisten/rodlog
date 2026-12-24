# Explicit command tracing for Bash scripts.
# Source this file before using section and run.

section() {
  if command -v rodlog_context >/dev/null 2>&1; then
    rodlog_context
  fi
  printf '\n=== %s ===\n' "$*"
}

run() {
  local step_status=0
  local arg

  printf '$'

  for arg in "$@"; do
    printf ' %q' "$arg"
  done

  printf '\n'

  local started finished elapsed

  started=$(date +%s%N)

  "$@" || step_status=$?

  finished=$(date +%s%N)

  elapsed=$((finished - started))

  if (( elapsed < 0 )); then
    elapsed=0
  fi

  if command -v _rodlog_step_result >/dev/null 2>&1; then
    _rodlog_step_result "$elapsed" "$step_status"
  else
    builtin printf 'RODLOG DURATION NS: %s\n' "$elapsed"
    builtin printf 'EXIT CODE: %d\n' "$step_status"
  fi

  return "$step_status"
}
