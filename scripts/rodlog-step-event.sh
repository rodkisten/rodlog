# Session-scoped step metadata.

if ! command -v _rodlog_emit >/dev/null 2>&1; then
  if [[ -n ${BASH_VERSION:-} ]]; then
    source "${BASH_SOURCE[0]%/*}/rodlog-context.sh"
  elif [[ -n ${ZSH_VERSION:-} ]]; then
    source "${${(%):-%x}:A:h}/rodlog-context.sh"
  fi
fi

_rodlog_step_result() {
  local duration="$1"
  local step_status="$2"

  command -v _rodlog_output_allowed >/dev/null 2>&1 ||
    return 0

  _rodlog_output_allowed || return 0

  case "$duration" in
    ''|*[!0-9]*) return 0 ;;
  esac

  case "$step_status" in
    ''|*[!0-9]*) return 0 ;;
  esac

  if [[ ${RODLOG_STEP_PROTOCOL:-0} == 1 ]] &&
     _rodlog_metadata_allowed; then
    _rodlog_emit cwd "result:$duration:$step_status"
    rodlog_control_emit result "$duration:$step_status"
    return 0
  fi

  builtin printf 'RODLOG DURATION NS: %s\n' "$duration"
  builtin printf 'EXIT CODE: %d\n' "$step_status"
}
