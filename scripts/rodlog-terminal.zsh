# Start the terminal transport before the user's interactive configuration.
# The child owns a real PTY; the outer shell does not evaluate command text.
_rodlog_terminal_bootstrap() {
  emulate -L zsh
  [[ -o interactive && -t 0 && -t 1 && -t 2 ]] || return 0
  [[ -z ${ZSH_EXECUTION_STRING:-} && ${RODLOG_TERMINAL:-1} != 0 ]] || return 0
  [[ -z ${RODLOG_TERMINAL_ACTIVE:-} && ${TERM:-dumb} != dumb ]] || return 0
  [[ $OSTYPE == linux* ]] || return 0

  local binary candidate
  local shell=${commands[zsh]:-}
  [[ -n $shell && -x $shell ]] || return 0
  (( $+commands[script] )) || return 0

  # Prefer a compatible binary; never silently downgrade the PTY protocol.
  local -a candidates
  if [[ -n ${RODLOG_TERMINAL_BINARY:-} ]]; then
    candidates=( "$RODLOG_TERMINAL_BINARY" )
  else
    candidates=( "$HOME/.local/bin/rodlog" )
    for candidate in $path; do
      [[ -n $candidate ]] && candidates+=( "$candidate/rodlog" )
    done
  fi
  local -A seen
  local -i found=0
  for candidate in "${candidates[@]}"; do
    [[ -x $candidate && -f $candidate ]] || continue
    local resolved=${candidate:A}
    [[ -z ${seen[$resolved]:-} ]] || continue
    seen[$resolved]=1
    found=1
    if "$candidate" terminal-filter --check-pty-v2 >/dev/null 2>&1; then
      binary=$candidate
      break
    fi
  done
  if [[ -z $binary ]]; then
    (( found )) && print -u2 -- 'rodlog: no compatible PTY v2 binary; rebuild or set RODLOG_TERMINAL_BINARY'
    return 0
  fi

  local -x RODLOG_TERMINAL_ACTIVE=1

  local -x RODLOG_STEP_PROTOCOL=0

  if "$binary" terminal-filter --check-step-v1 >/dev/null 2>&1; then
    RODLOG_STEP_PROTOCOL=1
  fi

  local -x RODLOG_TERMINAL_MARKER="${RANDOM}${RANDOM}$$"
  local -x RODLOG_TERMINAL_PILL="${RODLOG_TERMINAL_PILL:-1}"
  [[ $(command script --version 2>/dev/null) == *util-linux* ]] || return 0

  # util-linux script normally starts $SHELL -c before Zsh -i, which would
  # source .zshenv twice. Use /bin/sh for this internal exec-only launcher,
  # restoring the user's SHELL variable inside the child.
  local recall_directory=""
  local -x RODLOG_RECALL_SOCKET=""

  if [[ ${RODLOG_RECALL:-1} != 0 ]]; then
    recall_directory=$(
      umask 077
      mktemp -d /tmp/rodlog-recall.XXXXXXXX
    ) || recall_directory=""

    if [[ -n $recall_directory ]]; then
      RODLOG_RECALL_SOCKET="$recall_directory/s"
    fi
  fi


  local control_directory=""
  local -x RODLOG_CONTROL_SOCKET=""
  local -x RODLOG_CONTROL_BINARY="$binary"

  if [[ ${RODLOG_CONTROL_ENABLED:-0} == 1 ]] &&
     "$binary" control --check-datagram-v1 >/dev/null 2>&1; then
    control_directory=$(
      umask 077
      mktemp -d /tmp/rodlog-control.XXXXXXXX
    ) || control_directory=""

    if [[ -n $control_directory ]]; then
      RODLOG_CONTROL_SOCKET="$control_directory/s"
    fi
  fi

  local original_shell=${SHELL:-$shell}
  local invocation="SHELL=${(qq)original_shell} exec ${(qq)shell} -i"
  SHELL=/bin/sh command script --quiet --flush --return --command "$invocation" /dev/null |
    "$binary" terminal-filter
  local -a result=( "${pipestatus[@]}" )

  if [[ -n $recall_directory ]]; then
    command rm -f -- "$RODLOG_RECALL_SOCKET"
    command rmdir -- "$recall_directory" 2>/dev/null || :
  fi


  if [[ -n $control_directory ]]; then
    command rm -f -- "$RODLOG_CONTROL_SOCKET"
    command rmdir -- "$control_directory" 2>/dev/null || :
  fi

  exit "${result[1]}"
}

_rodlog_terminal_bootstrap
unfunction _rodlog_terminal_bootstrap
