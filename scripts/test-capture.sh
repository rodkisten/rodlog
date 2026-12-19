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
