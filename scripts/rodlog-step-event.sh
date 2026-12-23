# Session-scoped step metadata.

_rodlog_step_result() {
  local duration="$1"
  local status="$2"

  if [[ ${RODLOG_STEP_PROTOCOL:-0} == 1 &&
        ${RODLOG_TERMINAL_ACTIVE:-0} == 1 &&
        -n ${RODLOG_TERMINAL_MARKER:-} ]]; then

    builtin printf \
      '\033]777;rodlog;%s;cwd;result:%s:%s\007' \
      "$RODLOG_TERMINAL_MARKER" \
      "$duration" \
      "$status"

    return 0
  fi

  builtin printf \
    'RODLOG DURATION NS: %s\n' \
    "$duration"

  builtin printf \
    'EXIT CODE: %d\n' \
    "$status"
}
