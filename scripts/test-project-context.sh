#!/usr/bin/env bash

set -Eeuo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

TMP=$(mktemp -d)

trap 'rm -rf "$TMP"' EXIT

mkdir -p "$TMP/orb" "$TMP/jardim"

cat > "$TMP/previous.sh" <<'ENV'
export RODLOG_PREVIOUS_ENV_LOADED=1
ENV

export RODLOG_TERMINAL_ACTIVE=1
export RODLOG_TERMINAL_MARKER=context-test
export RODLOG_PREVIOUS_BASH_ENV="$TMP/previous.sh"
export BASH_ENV="$ROOT/scripts/rodlog-bash-env.sh"
export TEST_ROOT="$TMP"

bash -Eeuo pipefail <<'NESTED' > "$TMP/output"

test "$RODLOG_PREVIOUS_ENV_LOADED" = 1

declare -F section >/dev/null
declare -F run >/dev/null
declare -F rodlog_context >/dev/null

cd "$TEST_ROOT/orb"

section TYPECHECK
run true

(
  cd "$TEST_ROOT/jardim"

  section BUILD

  status=0
  run bash -c 'exit 7' || status=$?

  test "$status" = 7
)

section DEPLOY

bash -Eeuo pipefail <<'DEEP'
declare -F section >/dev/null
section NESTED
run true
DEEP

test "$PWD" = "$TEST_ROOT/orb"

NESTED

python3 - "$TMP/output" "$TMP" <<'PY'
import pathlib
import sys

data = pathlib.Path(sys.argv[1]).read_bytes()
root = pathlib.Path(sys.argv[2])

# Redirected streams are machine output.
# Directory metadata belongs to the terminal transport.
assert b"\x1b]777;rodlog;" not in data
assert b"RODLOG DURATION NS:" not in data
assert b"EXIT CODE:" not in data

for heading in (
    b"=== TYPECHECK ===",
    b"=== BUILD ===",
    b"=== DEPLOY ===",
    b"=== NESTED ===",
):
    assert heading in data, heading

assert b"$ true" in data
assert b"exit" in data

print("PASS: inherited Bash environment")
print("PASS: previous BASH_ENV preserved")
print("PASS: nested heredocs")
print("PASS: subshell directory restoration")
print("PASS: explicit command status")
PY
