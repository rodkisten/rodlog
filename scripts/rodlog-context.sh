# Shared Bash and Zsh metadata transport.

_rodlog_output_allowed() {
  [[ ${RODLOG_MACHINE_OUTPUT:-0} != 1 &&
     -t 1 && -t 2 ]] || return 1

  if [[ -n ${BASH_VERSION:-} ]]; then
    (( BASH_SUBSHELL == 0 )) || return 1
  fi

  if [[ -n ${ZSH_VERSION:-} ]]; then
    (( ZSH_SUBSHELL == 0 )) || return 1
  fi

  return 0
}

_rodlog_metadata_allowed() {
  _rodlog_output_allowed || return 1

  [[ ${RODLOG_TERMINAL_ACTIVE:-0} == 1 &&
     -n ${RODLOG_TERMINAL_MARKER:-} ]]
}

_rodlog_emit() {
  _rodlog_metadata_allowed || return 0

  local event="${1:-}"
  local payload="${2:-}"
  local frame

  case "$event" in
    begin|end)
      [[ -z $payload ]] || return 0
      frame="$event"
      ;;
    cwd)
      [[ -n $payload ]] || return 0
      frame="cwd:$payload"
      ;;
    *)
      return 0
      ;;
  esac

  # Reject control bytes and protocol delimiters.
  case "$RODLOG_TERMINAL_MARKER" in
    *[!a-zA-Z0-9_.-]*)
      return 0
      ;;
  esac

  case "$payload" in
    *[!a-zA-Z0-9_./+=:-]*)
      return 0
      ;;
  esac

  # The renderer uses semicolons between envelope fields,
  # including the cwd event and its payload.
  if [[ $event == cwd ]]; then
    frame="cwd;$payload"
  fi

  builtin printf '\033]777;rodlog;%s;%s\007' \
    "$RODLOG_TERMINAL_MARKER" "$frame"
}

rodlog_context() {
  _rodlog_metadata_allowed || return 0

  local directory="${1:-$PWD}"
  local encoded

  encoded=$(
    builtin printf '%s' "$directory" |
      command base64 |
      command tr -d '\r\n'
  ) || return 0

  _rodlog_emit cwd "$encoded"
  rodlog_control_emit cwd "$encoded"
}


# Explicit experimental control transport.
# Never used implicitly by directory or prompt hooks.
# The caller owns the dedicated descriptor.
rodlog_control_emit() {
  [[ ${RODLOG_CONTROL_ENABLED:-0} == 1 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 &&
     ${RODLOG_TERMINAL_ACTIVE:-0} == 1 ]] ||
    return 0


  if [[ -n ${RODLOG_CONTROL_SOCKET:-} ]]; then
    _rodlog_output_allowed || return 0

    local control_binary="${RODLOG_CONTROL_BINARY:-rodlog}"

    command "$control_binary" control emit       "${1:-}" "${2:-}" >/dev/null 2>&1 || :

    return 0
  fi

  local control_fd="${RODLOG_CONTROL_FD:-}"
  local event="${1:-}"
  local payload="${2:-}"
  local marker="${RODLOG_TERMINAL_MARKER:-}"

  # Only dedicated descriptors in a bounded range.
  case "$control_fd" in
    [3-9]|[1-9][0-9]) ;;
    *) return 0 ;;
  esac

  case "$marker" in
    ''|*[!a-zA-Z0-9_.-]*) return 0 ;;
  esac

  # No arbitrary command text or terminal control bytes.
  case "$event" in
    cwd|step|result) ;;
    *) return 0 ;;
  esac

  case "$payload" in
    ''|*[!a-zA-Z0-9_./+=:-]*) return 0 ;;
  esac

  # Keep each frame bounded.
  (( ${#payload} <= 2048 )) || return 0
  (( ${#marker} <= 128 )) || return 0

  # Reject ephemeral subshells. A separately launched
  # script can explicitly inherit the control descriptor.
  if [[ -n ${BASH_VERSION:-} ]]; then
    (( BASH_SUBSHELL == 0 )) || return 0
  fi

  if [[ -n ${ZSH_VERSION:-} ]]; then
    (( ZSH_SUBSHELL == 0 )) || return 0
  fi

  # Silence transport failures. Never fall back to
  # stdout, stderr or /dev/tty.
  {
    builtin printf 'RLC1;%s;%s;%s\n' \
      "$marker" "$event" "$payload" >&"$control_fd"
  } 2>/dev/null || true

  return 0
}
