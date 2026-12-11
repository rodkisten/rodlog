# Start the terminal transport before the user's interactive configuration.
# The child owns a real PTY; the outer shell does not evaluate command text.
_rodlog_terminal_bootstrap() {
  emulate -L zsh
  [[ -o interactive && -t 0 && -t 1 && -t 2 ]] || return 0
  [[ -z ${ZSH_EXECUTION_STRING:-} && ${RODLOG_TERMINAL:-1} != 0 ]] || return 0
  [[ -z ${RODLOG_TERMINAL_ACTIVE:-} && ${TERM:-dumb} != dumb ]] || return 0
  [[ $OSTYPE == linux* ]] || return 0

  local binary=${commands[rodlog]:-$HOME/.local/bin/rodlog}
  local shell=${commands[zsh]:-}
  [[ -n $shell && -x $shell ]] || return 0
  (( $+commands[script] )) || return 0
  if [[ ! -x $binary ]] || ! "$binary" terminal-filter --check >/dev/null 2>&1; then
    # A stale PATH entry must not hide a newly installed standard binary.
    binary="$HOME/.local/bin/rodlog"
    [[ -x $binary ]] && "$binary" terminal-filter --check >/dev/null 2>&1 || return 0
  fi
  [[ $(command script --version 2>/dev/null) == *util-linux* ]] || return 0

  local -x RODLOG_TERMINAL_ACTIVE=1
  local -x RODLOG_TERMINAL_MARKER=""
  if [[ ${RODLOG_TERMINAL_PILL:-1} != 0 ]] && "$binary" terminal-filter --check-pill >/dev/null 2>&1; then
    RODLOG_TERMINAL_MARKER="${RANDOM}${RANDOM}$$"
  fi
  # Login startup has already run in the outer shell; only run .zshrc again.
  local invocation="${(q)shell} -i"
  command script --quiet --flush --return --command "$invocation" /dev/null |
    "$binary" terminal-filter
  local -a result=( "${pipestatus[@]}" )
  exit "${result[1]}"
}

_rodlog_terminal_bootstrap
unfunction _rodlog_terminal_bootstrap
