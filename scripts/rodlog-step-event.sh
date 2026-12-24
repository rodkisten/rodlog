# Session-scoped step metadata.

_rodlog_step_result() {
  local duration="$1"
  local step_status="$2"

  # Do not emit OSC or legacy textual metadata into
  # captured command streams.
  if [[ ${RODLOG_MACHINE_OUTPUT:-0} == 1 ||
        ! -t 1 || ! -t 2 ]]; then
    return 0
  fi

  if [[ -n ${BASH_VERSION:-} ]]; then
    (( BASH_SUBSHELL == 0 )) || return 0
  fi

  if [[ -n ${ZSH_VERSION:-} ]]; then
    (( ZSH_SUBSHELL == 0 )) || return 0
  fi

  if [[ ${RODLOG_STEP_PROTOCOL:-0} == 1 &&
        ${RODLOG_TERMINAL_ACTIVE:-0} == 1 &&
        -n ${RODLOG_TERMINAL_MARKER:-} ]]; then

    builtin printf \
      '\033]777;rodlog;%s;cwd;result:%s:%s\007' \
      "$RODLOG_TERMINAL_MARKER" \
      "$duration" \
      "$step_status"

    return 0
  fi

  builtin printf \
    'RODLOG DURATION NS: %s\n' \
    "$duration"

  builtin printf \
    'EXIT CODE: %d\n' \
    "$step_status"
}
