# Refresh context immediately before explicit printf headings.
# Preserve printf -v, normal output and existing custom functions.

[[ -n ${BASH_VERSION:-} ]] || return 0

if ! declare -F printf >/dev/null; then
  printf() {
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
