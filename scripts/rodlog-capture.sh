# Source from Bash or Zsh. Capture output without reading the terminal.
rodlog_capture() (
  umask 077
  local root session
  root="${XDG_STATE_HOME:-$HOME/.local/state}/rodlog/captures"
  mkdir -p -- "$root" || return 1
  session=$(mktemp -d "$root/session.XXXXXXXX") || return 1
  printf 'Rodlog capture: %s\n' "$session" >&2
  cat | tee "$session/output.log"
  local status=$?
  printf '%s\n' "$status" > "$session/capture.exit"
  return "$status"
)

# Pass an explicit session directory printed by rodlog_capture.
rodlog_recover() (
  if [ "$#" -ne 1 ]; then
    printf 'Usage: rodlog_recover SESSION_DIRECTORY\n' >&2
    return 2
  fi
  cat -- "$1/output.log"
)
