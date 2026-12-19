# Source from Bash or Zsh. Capture output without reading the terminal.
rodlog_capture() (
  umask 077
  local root session status
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  mkdir -p -- "$root" || return 1
  session=$(mktemp -d "$root/session.XXXXXXXX") || return 1
  printf 'Rodlog capture: %s\n' "$session" >&2
  tee --output-error=warn "$session/output.log" || {
    status=$?
    printf '%s\n' "$status" > "$session/capture.exit"
    return "$status"
  }
  printf '0\n' > "$session/capture.exit" || return 1
  if [[ "${1:-}" == "--copy" ]]; then
    rodlog_recover_copy "$session"
  fi
)

rodlog_latest_capture() (
  local root
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  [[ -d "$root" ]] || return 1
  find "$root" -mindepth 2 -maxdepth 2 -type f -name output.log \
    -printf '%T@ %h\n' | sort -nr | sed -n '1s/^[^ ]* //p'
)

rodlog_recover() (
  local session
  if [[ "$#" -eq 0 || "$1" == "--latest" ]]; then
    session=$(rodlog_latest_capture) || return 1
  elif [[ "$#" -eq 1 ]]; then
    session="$1"
  else
    printf 'Usage: rodlog_recover [--latest|SESSION_DIRECTORY]\n' >&2
    return 2
  fi
  [[ -n "$session" && -f "$session/output.log" ]] || {
    printf 'No capture found\n' >&2
    return 1
  }
  cat -- "$session/output.log"
)

# Clipboard backend must accept stdin without prompting.
rodlog_recover_copy() (
  local session
  if [[ "$#" -eq 1 ]]; then
    session="$1"
  elif [[ "$#" -eq 0 ]]; then
    session=$(rodlog_latest_capture) || return 1
  else
    return 2
  fi
  [[ -n "$session" && -f "$session/output.log" ]] || return 1
  if ! command -v copy >/dev/null 2>&1; then
    printf 'Clipboard backend unavailable; capture retained: %s\n' "$session" >&2
    return 127
  fi
  copy < "$session/output.log"
)

# Run a noninteractive command with a bounded lifetime and persistent output.
# This is opt-in: never change stdin for ordinary interactive shell commands.
rodlog_guard() (
  set -o pipefail
  if [[ "$#" -eq 0 ]]; then
    printf 'Usage: rodlog_guard COMMAND [ARG...]\n' >&2
    return 2
  fi
  export CI=true GIT_TERMINAL_PROMPT=0 GIT_EDITOR=true
  export GIT_PAGER=cat PAGER=cat GH_PROMPT_DISABLED=1
  if ! command -v setsid >/dev/null 2>&1; then
    printf "Execution Guard requires setsid for TTY isolation\n" >&2
    return 127
  fi
  setsid --wait timeout --kill-after=5s "${RODLOG_GUARD_TIMEOUT:-300s}" "$@" </dev/null 2>&1 |
    rodlog_capture
)

# Opt-in replacement for interactive copy-wait.
rodlog_cw() (
  rodlog_capture --copy
)

# List captures without reading their contents or requiring a terminal.
rodlog_sessions() (
  local root session state
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  [[ -d "$root" ]] || return 0
  for session in "$root"/session.*; do
    [[ -d "$session" && ! -L "$session" && -f "$session/output.log" ]] || continue
    state=unfinished
    [[ ! -f "$session/capture.exit" ]] || state=closed
    printf '%s\t%s\n' "$state" "$session"
  done
)
