# Start the terminal transport before the user's interactive configuration.
# The child owns a real PTY; the outer shell does not evaluate command text.
_rodlog_terminal_bootstrap() {
  emulate -L zsh
  [[ -o interactive && -t 0 && -t 1 && -t 2 ]] || return 0
  [[ -z ${ZSH_EXECUTION_STRING:-} && ${RODLOG_TERMINAL:-1} != 0 ]] || return 0
  [[ -z ${RODLOG_TERMINAL_ACTIVE:-} && ${TERM:-dumb} != dumb ]] || return 0
  [[ $OSTYPE == linux* ]] || return 0

  # Prefer the installed executable over version-manager shims.
  local binary="$HOME/.local/bin/rodlog"
  local shell=${commands[zsh]:-}
  [[ -n $shell && -x $shell ]] || return 0
  (( $+commands[script] )) || return 0
  [[ -x $binary ]] || binary=${commands[rodlog]:-}
  [[ -n $binary && -x $binary ]] || return 0

  local -x RODLOG_TERMINAL_ACTIVE=1
  local -x RODLOG_TERMINAL_MARKER=""
  # The new capability probe also confirms terminal-filter support.
  if "$binary" terminal-filter --check-pill >/dev/null 2>&1; then
    [[ ${RODLOG_TERMINAL_PILL:-1} == 0 ]] || RODLOG_TERMINAL_MARKER="${RANDOM}${RANDOM}$$"
  elif ! "$binary" terminal-filter --check >/dev/null 2>&1; then
    return 0
  fi
  [[ $(command script --version 2>/dev/null) == *util-linux* ]] || return 0

  # util-linux script normally starts $SHELL -c before Zsh -i, which would
  # source .zshenv twice. Use /bin/sh for this internal exec-only launcher,
  # restoring the user's SHELL variable inside the child.
  local original_shell=${SHELL:-$shell}
  local invocation="SHELL=${(qq)original_shell} exec ${(qq)shell} -i"
  SHELL=/bin/sh command script --quiet --flush --return --command "$invocation" /dev/null |
    "$binary" terminal-filter
  local -a result=( "${pipestatus[@]}" )
  exit "${result[1]}"
}

_rodlog_terminal_bootstrap
unfunction _rodlog_terminal_bootstrap
