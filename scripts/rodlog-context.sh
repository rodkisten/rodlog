# Compatible with Bash and Zsh.
# Emit metadata only inside an active Rodlog transport.

rodlog_context() {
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

  printf '\033]777;rodlog;%s;cwd;%s\007' \
    "$RODLOG_TERMINAL_MARKER" \
    "$encoded"
}
