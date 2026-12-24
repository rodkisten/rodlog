# Compatible with Bash and Zsh.
# Emit metadata only inside an active Rodlog transport.

# Metadata must never enter captured machine output.
_rodlog_metadata_allowed() {
  [[ ${RODLOG_TERMINAL_ACTIVE:-0} == 1 &&
     -n ${RODLOG_TERMINAL_MARKER:-} &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 &&
     -t 1 && -t 2 ]] || return 1

  if [[ -n ${BASH_VERSION:-} ]]; then
    (( BASH_SUBSHELL == 0 )) || return 1
  fi

  if [[ -n ${ZSH_VERSION:-} ]]; then
    (( ZSH_SUBSHELL == 0 )) || return 1
  fi

  return 0
}

rodlog_context() {
  _rodlog_metadata_allowed || return 0
  [[ ${RODLOG_TERMINAL_ACTIVE:-} == 1 ]] ||
    return 0

  [[ -n ${RODLOG_TERMINAL_MARKER:-} ]] ||
    return 0

  local directory="${1:-$PWD}"
  local encoded

  encoded=$(
    printf '%s' "$directory" |
      command base64 |
      command tr -d '\r\n'
  ) || return 0

  builtin printf '\033]777;rodlog;%s;cwd;%s\007' \
    "$RODLOG_TERMINAL_MARKER" \
    "$encoded"
}
