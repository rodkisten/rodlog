# Bash-only directory tracking.
# Do not replace existing user-defined directory functions.

[[ -n ${BASH_VERSION:-} ]] || return 0

_rodlog_directory_changed() {
  if declare -F rodlog_context >/dev/null; then
    rodlog_context || true
  fi

  return 0
}

if ! declare -F cd >/dev/null; then
  cd() {
    local status=0

    builtin cd "$@" || status=$?

    if (( status == 0 )); then
      _rodlog_directory_changed
    fi

    return "$status"
  }
fi

if ! declare -F pushd >/dev/null; then
  pushd() {
    local status=0

    builtin pushd "$@" || status=$?

    if (( status == 0 )); then
      _rodlog_directory_changed
    fi

    return "$status"
  }
fi

if ! declare -F popd >/dev/null; then
  popd() {
    local status=0

    builtin popd "$@" || status=$?

    if (( status == 0 )); then
      _rodlog_directory_changed
    fi

    return "$status"
  }
fi

_rodlog_directory_changed
