#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
source ./rodlog-capture.sh
tmp=$(mktemp -d)
export tmp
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
export RODLOG_CAPTURE_SCRIPT="$(pwd)/rodlog-capture.sh"
RODLOG_COPY_MODE=backend script --quiet --return --command 'bash -c '\''source "$RODLOG_CAPTURE_SCRIPT"; rodlog_guard bash -c "if ( : </dev/tty ) 2>/dev/null; then exit 91; fi; echo TTY_ISOLATED"'\''' /dev/null > "$tmp/tty.out"
grep -q TTY_ISOLATED "$tmp/tty.out"

# A newer unrelated capture must never steal the clipboard payload.
export XDG_STATE_HOME="$tmp/cw"
mkdir -p "$XDG_STATE_HOME/rodlog/captures/session.unrelated"
printf 'unrelated\n' > "$XDG_STATE_HOME/rodlog/captures/session.unrelated/output.log"
touch -t 203701010000 "$XDG_STATE_HOME/rodlog/captures/session.unrelated/output.log"
copy() { cat > "$tmp/cw.clipboard"; }
printf 'exact session\n' | rodlog_cw > "$tmp/cw.out"
cmp "$tmp/cw.out" "$tmp/cw.clipboard"
grep -Fxq 'exact session' "$tmp/cw.clipboard"
copy() { return 42; }
if printf 'retained on failure\n' | rodlog_cw > "$tmp/cw.out"; then
  exit 1
else
  [[ $? == 42 ]]
fi
grep -Fxq 'retained on failure' "$XDG_STATE_HOME"/rodlog/captures/session.*/output.log
printf 'PASS automatic copy and exact session retention\n'

export XDG_STATE_HOME="$tmp/retention"
root="$XDG_STATE_HOME/rodlog/captures"
for name in old new partial; do
  mkdir -p "$root/session.$name"
  printf '%s\n' "$name" > "$root/session.$name/output.log"
done
printf '0\n' > "$root/session.old/capture.exit"
printf '0\n' > "$root/session.new/capture.exit"
touch -t 202001010000 "$root/session.old/capture.exit"
touch -t 202101010000 "$root/session.new/capture.exit"
rodlog_sessions > "$tmp/sessions"
grep -q 'unfinished.*session.partial' "$tmp/sessions"
grep -q 'closed.*session.new' "$tmp/sessions"
rodlog_prune 1
[[ ! -e "$root/session.old" ]]
[[ -f "$root/session.new/output.log" ]]
[[ -f "$root/session.partial/output.log" ]]
rodlog_prune 0
[[ ! -e "$root/session.new" ]]
[[ -f "$root/session.partial/output.log" ]]
printf 'PASS inventory and retention\n'

# Watchdog must warn without terminating a quiet command.
export XDG_STATE_HOME="$tmp/watchdog"
export RODLOG_WATCHDOG=1 RODLOG_WATCHDOG_IDLE=1 RODLOG_GUARD_TIMEOUT=10s
rodlog_guard bash -c 'printf "start\n"; sleep 3; printf "done\n"' > "$tmp/watchdog.out" 2> "$tmp/watchdog.err"
grep -Fxq done "$tmp/watchdog.out"
grep -q 'no output for at least 1s' "$tmp/watchdog.err"
[[ $(grep -c 'no output for at least' "$tmp/watchdog.err") == 1 ]]
rodlog_recover --latest > "$tmp/watchdog.recovered"
cmp "$tmp/watchdog.out" "$tmp/watchdog.recovered"
unset RODLOG_WATCHDOG RODLOG_WATCHDOG_IDLE
printf 'PASS advisory watchdog and clean capture\n'

export XDG_STATE_HOME="$tmp/metadata"
if rodlog_guard bash -c 'echo metadata; exit 23' > "$tmp/meta.out"; then
  exit 1
else
  [[ $? == 23 ]]
fi
session=$(rodlog_latest_capture)
[[ $(cat "$session/command.exit") == 23 ]]
[[ $(cat "$session/capture.exit") == 0 ]]
[[ $(cat "$session/finished.at") -ge $(cat "$session/started.at") ]]
rodlog_prune 0
[[ ! -e "$session" ]]
printf 'PASS independent command metadata and retention\n'

export XDG_STATE_HOME="$tmp/clipboard-timeout"
printf 'retained\n' | rodlog_capture >/dev/null
copy() { sleep 30; }
if RODLOG_COPY_TIMEOUT=0.2s rodlog_recover_copy; then
  exit 1
else
  [[ $? == 124 ]]
fi
[[ $(rodlog_recover --latest) == retained ]]
printf 'PASS bounded clipboard recovery\n'

export XDG_STATE_HOME="$tmp/zsh"
zsh -f -c '
  source "$RODLOG_CAPTURE_SCRIPT"
  copy() { cat > "$tmp/zsh.clipboard"; }
  printf "zsh recovery\n" | rodlog_cw >/dev/null || exit 1
  [[ $(cat "$tmp/zsh.clipboard") == "zsh recovery" ]] || exit 2
  rodlog_guard bash -c "exit 23"
  [[ $? == 23 ]] || exit 3
  copy() { sleep 30; }
  RODLOG_COPY_TIMEOUT=0.2s rodlog_recover_copy
  [[ $? == 124 ]] || exit 4
'
printf 'PASS zsh guard and clipboard\n'

# Exercise an executable clipboard backend that needs a controlling terminal.
export XDG_STATE_HOME="$tmp/clipboard-pty"
mkdir -p "$tmp/bin"
cat > "$tmp/bin/copy" <<'COPY'
#!/usr/bin/env bash
test -w /dev/tty || exit 1
printf 'clipboard tty available\n' > /dev/tty || exit 1
cat > "$tmp/pty.clipboard"
COPY
chmod +x "$tmp/bin/copy"
export PATH="$tmp/bin:$PATH"
RODLOG_COPY_MODE=backend script --quiet --return --command 'bash -c '\''source "$RODLOG_CAPTURE_SCRIPT"; printf "pty recovery\n" | rodlog_cw'\''' /dev/null > "$tmp/pty.out"
grep -q 'clipboard tty available' "$tmp/pty.out"
[[ $(cat "$tmp/pty.clipboard") == "pty recovery" ]]
printf 'PASS clipboard controlling terminal\n'

export XDG_STATE_HOME="$tmp/osc52"
script --quiet --return --command 'bash -c '\''source "$RODLOG_CAPTURE_SCRIPT"; printf "hello" | rodlog_cw'\''' /dev/null > "$tmp/osc52.out"
grep -Fq "$(printf '\033]52;c;aGVsbG8=\007')" "$tmp/osc52.out"
printf 'PASS direct OSC52 terminal output\n'

# Active transport with redirected descriptors must not invoke the legacy backend.
export XDG_STATE_HOME="$tmp/osc52-pipe"
printf 'pipe recovery' | RODLOG_TERMINAL_ACTIVE=1 rodlog_cw > "$tmp/pipe.stdout" 2> "$tmp/pipe.stderr"
grep -Fq "$(printf '\033]52;c;cGlwZSByZWNvdmVyeQ==\007')" "$tmp/pipe.stderr"
[[ $(rodlog_recover --latest) == "pipe recovery" ]]
printf 'PASS OSC52 active transport pipe\n'

export XDG_STATE_HOME="$tmp/osc52-stdout"
script --quiet --return --command 'bash -c '\''source "$RODLOG_CAPTURE_SCRIPT"; printf "hello" | rodlog_cw 2>/dev/null'\''' /dev/null > "$tmp/osc52-stdout.out"
grep -Fq "$(printf '\033]52;c;aGVsbG8=\007')" "$tmp/osc52-stdout.out"
printf 'PASS OSC52 stdout fallback\n'
