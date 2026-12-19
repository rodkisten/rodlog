# Explicit command tracing for Bash scripts.
# Source this file before using section and run.

section() {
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

  "$@" || status=$?

  if (( status != 0 )); then
    printf 'EXIT CODE: %d\n' "$status"
  fi

  return "$status"
}
