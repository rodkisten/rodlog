# Source from Bash or Zsh. Capture output without reading the terminal.
rodlog_capture() (
  umask 077
  local root session exit_status
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  mkdir -p -- "$root" || return 1
  session=$(mktemp -d "$root/session.XXXXXXXX") || return 1
  date +%s > "$session/started.at" || return 1
  printf 'Rodlog capture: %s\n' "$session" >&2
  local watchdog_pid=""
  if [[ "${RODLOG_WATCHDOG:-0}" == 1 ]]; then
    : > "$session/output.log" || return 1
    rodlog_watchdog "$session" </dev/null >&2 &
    watchdog_pid=$!
    trap 'if [[ -n "$watchdog_pid" ]]; then kill "$watchdog_pid" 2>/dev/null || :; wait "$watchdog_pid" 2>/dev/null || :; fi' EXIT
  fi
  tee --output-error=warn "$session/output.log" || {
    exit_status=$?
    printf '%s\n' "$exit_status" > "$session/capture.exit"
    return "$exit_status"
  }
  if [[ -n "${RODLOG_COMMAND_STATUS_FILE:-}" && -s "$RODLOG_COMMAND_STATUS_FILE" ]]; then
    cat -- "$RODLOG_COMMAND_STATUS_FILE" > "$session/command.exit" || return 1
  fi
  date +%s > "$session/finished.at" || return 1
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
  if [[ -n "${ZSH_VERSION:-}" ]] && (( $+functions[copy] )); then
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" zsh -f -c "$(functions copy)"
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" copy < "$session/output.log"
  elif [[ -n "${BASH_VERSION:-}" ]]; then
    export -f copy
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" bash -c 'copy' < "$session/output.log"
  else
    printf 'Clipboard backend cannot be isolated; capture retained: %s\n' "$session" >&2
    return 127
  fi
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
  local status_file exit_status
  status_file=$(mktemp) || return 1
  trap 'rm -f -- "$status_file"' EXIT
  export RODLOG_COMMAND_STATUS_FILE="$status_file"
  (
    exit_status=0
    setsid --wait timeout --kill-after=5s "${RODLOG_GUARD_TIMEOUT:-300s}" "$@" </dev/null 2>&1 || exit_status=$?
    printf '%s\n' "$exit_status" > "$status_file"
    exit "$exit_status"
  ) | rodlog_capture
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

# Explicit retention sweep. Never remove unfinished captures.
rodlog_prune() (
  local root keep session stamp count=0
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  keep="${1:-20}"
  case "$keep" in
    ''|*[!0-9]*) return 2 ;;
  esac
  [[ ${#keep} -le 6 ]] || return 2
  keep=$((10#$keep))
  [[ -d "$root" && ! -L "$root" ]] || return 0
  while IFS= read -r -d '' entry; do
    session="${entry#* }"
    [[ -d "$session" && ! -L "$session" && -f "$session/capture.exit" && ! -L "$session/capture.exit" && -f "$session/output.log" ]] || continue
    count=$((count + 1))
    (( count > keep )) || continue
    rm -f -- "$session/output.log" "$session/capture.exit" "$session/started.at" "$session/finished.at" "$session/command.exit" || return 1
    rmdir -- "$session" || return 1
  done < <(find "$root" -mindepth 2 -maxdepth 2 -type f -name capture.exit -printf '%T@ %h\0' | sort -z -nr)
)

# Advisory only: silence does not establish that a process is blocked.
rodlog_watchdog() (
  local session="$1" idle="${RODLOG_WATCHDOG_IDLE:-15}" now modified warned=""
  case "$idle" in ''|*[!0-9]*) return 2 ;; esac
  [[ ${#idle} -le 6 ]] || return 2
  idle=$((10#$idle))
  (( idle > 0 )) || return 2
  while [[ -d "$session" && ! -f "$session/capture.exit" ]]; do
    modified=$(stat -c %Y "$session/output.log") || return 1
    now=$(date +%s) || return 1
    if (( now - modified >= idle )) && [[ "$warned" != "$modified" ]]; then
      printf 'Rodlog: no output for at least %ss; command may still be running. Capture: %s\n' "$idle" "$session" >&2
      warned="$modified"
    fi
    sleep 1
  done
)
\ncopy' < "$session/output.log"
  elif [[ -n "${ZSH_VERSION:-}" ]] && (( $+commands[copy] )); then
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" "${commands[copy]}" < "$session/output.log"
  elif [[ "$(type -t copy 2>/dev/null)" == file ]]; then
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" copy < "$session/output.log"
  elif [[ -n "${BASH_VERSION:-}" ]]; then
    export -f copy
    setsid --wait timeout --kill-after=1s "${RODLOG_COPY_TIMEOUT:-5s}" bash -c 'copy' < "$session/output.log"
  else
    printf 'Clipboard function requires an executable backend in Zsh; capture retained: %s\n' "$session" >&2
    return 127
  fi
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
  local status_file exit_status
  status_file=$(mktemp) || return 1
  trap 'rm -f -- "$status_file"' EXIT
  export RODLOG_COMMAND_STATUS_FILE="$status_file"
  (
    exit_status=0
    setsid --wait timeout --kill-after=5s "${RODLOG_GUARD_TIMEOUT:-300s}" "$@" </dev/null 2>&1 || exit_status=$?
    printf '%s\n' "$exit_status" > "$status_file"
    exit "$exit_status"
  ) | rodlog_capture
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

# Explicit retention sweep. Never remove unfinished captures.
rodlog_prune() (
  local root keep session stamp count=0
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  keep="${1:-20}"
  case "$keep" in
    ''|*[!0-9]*) return 2 ;;
  esac
  [[ ${#keep} -le 6 ]] || return 2
  keep=$((10#$keep))
  [[ -d "$root" && ! -L "$root" ]] || return 0
  while IFS= read -r -d '' entry; do
    session="${entry#* }"
    [[ -d "$session" && ! -L "$session" && -f "$session/capture.exit" && ! -L "$session/capture.exit" && -f "$session/output.log" ]] || continue
    count=$((count + 1))
    (( count > keep )) || continue
    rm -f -- "$session/output.log" "$session/capture.exit" "$session/started.at" "$session/finished.at" "$session/command.exit" || return 1
    rmdir -- "$session" || return 1
  done < <(find "$root" -mindepth 2 -maxdepth 2 -type f -name capture.exit -printf '%T@ %h\0' | sort -z -nr)
)

# Advisory only: silence does not establish that a process is blocked.
rodlog_watchdog() (
  local session="$1" idle="${RODLOG_WATCHDOG_IDLE:-15}" now modified warned=""
  case "$idle" in ''|*[!0-9]*) return 2 ;; esac
  [[ ${#idle} -le 6 ]] || return 2
  idle=$((10#$idle))
  (( idle > 0 )) || return 2
  while [[ -d "$session" && ! -f "$session/capture.exit" ]]; do
    modified=$(stat -c %Y "$session/output.log") || return 1
    now=$(date +%s) || return 1
    if (( now - modified >= idle )) && [[ "$warned" != "$modified" ]]; then
      printf 'Rodlog: no output for at least %ss; command may still be running. Capture: %s\n' "$idle" "$session" >&2
      warned="$modified"
    fi
    sleep 1
  done
)
