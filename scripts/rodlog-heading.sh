# Refresh context immediately before explicit printf headings.
# Preserve printf -v, normal output and existing custom functions.

[[ -n ${BASH_VERSION:-} ]] || return 0

if ! declare -F printf >/dev/null; then
  printf() {
    # printf -v and captured printf must remain silent
    # except for their original builtin behavior.
    if [[ ${1:-} == -v ||
          ${RODLOG_MACHINE_OUTPUT:-0} == 1 ||
          ! -t 1 || ! -t 2 ]] ||
       (( BASH_SUBSHELL != 0 )); then
      builtin printf "$@"
      return $?
    fi

    case "${1:-}" in
      *'=== '*)
        if declare -F rodlog_context >/dev/null; then
          rodlog_context || true
        fi
        ;;
    esac

    builtin printf "$@"
  }
fi
