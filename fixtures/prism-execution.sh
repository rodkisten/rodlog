#!/usr/bin/env bash
# Runs harmless local subprocesses and asserts their actual exit codes.
set -u
rodlog_bin="${RODLOG_BIN:-rodlog}"
check() {
  local expected="$1" actual=0
  shift
  "$rodlog_bin" exec --mode=transform --color=always --card-width=44 -- "$@" || actual=$?
  if [ "$actual" -ne "$expected" ]; then
    printf 'FAIL expected exit %s, got %s\n' "$expected" "$actual" >&2
    return 1
  fi
  printf 'PASS exit %s verified\n\n' "$actual"
}
check 0 sh -c 'echo "ERROR Synthetic error"; exit 0' || exit 1
check 7 sh -c 'echo "INFO Everything looks fine"; exit 7' || exit 1
check 143 sh -c 'echo "WARN Terminating"; kill -TERM $$' || exit 1
check 0 sh -c 'printf "%s\n" "$1"' sh 'argument with spaces' || exit 1
