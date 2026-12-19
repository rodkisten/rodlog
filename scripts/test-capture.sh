#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
source ./rodlog-capture.sh
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export XDG_STATE_HOME="$tmp"
printf 'first\nsecond\n' > "$tmp/expected"
rodlog_capture < "$tmp/expected" > "$tmp/actual"
cmp "$tmp/expected" "$tmp/actual"
sessions=("$tmp"/rodlog/captures/session.*)
[[ ${#sessions[@]} == 1 ]]
rodlog_recover "${sessions[0]}" > "$tmp/recovered"
cmp "$tmp/expected" "$tmp/recovered"
[[ $(cat "${sessions[0]}/capture.exit") == 0 ]]
[[ $(stat -c %a "${sessions[0]}") == 700 ]]
[[ $(stat -c %a "${sessions[0]}/output.log") == 600 ]]
printf 'PASS capture and recovery\n'
rodlog_recover --latest > "$tmp/latest"
cmp "$tmp/expected" "$tmp/latest"
mkdir -m 700 "$tmp/rodlog/captures/session.partial"
printf 'partial output\n' > "$tmp/rodlog/captures/session.partial/output.log"
touch -t 203701010000 "$tmp/rodlog/captures/session.partial/output.log"
rodlog_recover --latest > "$tmp/partial"
printf 'partial output\n' > "$tmp/partial.expected"
cmp "$tmp/partial.expected" "$tmp/partial"
[[ ! -e "$tmp/rodlog/captures/session.partial/capture.exit" ]]
printf 'PASS latest and unfinished capture recovery\n'

copy() {
  cat > "$tmp/clipboard"
}
rodlog_recover_copy
cmp "$tmp/partial.expected" "$tmp/clipboard"
copy() {
  return 42
}
if rodlog_recover_copy; then
  printf 'FAIL clipboard failure was ignored\n' >&2
  exit 1
else
  [[ $? == 42 ]]
fi
cmp "$tmp/partial.expected" "$tmp/rodlog/captures/session.partial/output.log"
printf 'PASS clipboard recovery and failure retention\n'

# Isolate guard tests from earlier synthetic timestamps.
export XDG_STATE_HOME="$tmp/guard"
rodlog_guard bash -c 'if read -r line; then exit 9; fi; printf "stdin closed\n"' > "$tmp/guard.out"
grep -Fxq 'stdin closed' "$tmp/guard.out"
if rodlog_guard bash -c 'printf "failed command\n"; exit 23' > "$tmp/guard.out"; then
  exit 1
else
  [[ $? == 23 ]]
fi
grep -Fxq 'failed command' "$tmp/guard.out"
export RODLOG_GUARD_TIMEOUT=0.2s
if rodlog_guard bash -c 'printf "before timeout\n"; sleep 5' > "$tmp/guard.out"; then
  exit 1
else
  [[ $? == 124 ]]
fi
rodlog_recover --latest > "$tmp/guard.recovered"
grep -Fxq 'before timeout' "$tmp/guard.recovered"
printf 'PASS execution guard\n'

# Verify isolation starting from a real controlling PTY.
export RODLOG_GUARD_TIMEOUT=5s
export RODLOG_CAPTURE_SCRIPT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/rodlog-capture.sh"
script --quiet --return --command 'bash -c '\''source "$RODLOG_CAPTURE_SCRIPT"; rodlog_guard bash -c "if ( : </dev/tty ) 2>/dev/null; then exit 91; fi; echo TTY_ISOLATED"'\''' /dev/null > "$tmp/tty.out"
grep -q TTY_ISOLATED "$tmp/tty.out"
