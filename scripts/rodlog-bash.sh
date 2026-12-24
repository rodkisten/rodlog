# Source after bash-preexec and prompt configuration.
if ! declare -F _rodlog_emit >/dev/null; then
  if [[ -r ${BASH_SOURCE[0]%/*}/rodlog-context.sh ]]; then
    source "${BASH_SOURCE[0]%/*}/rodlog-context.sh"
  fi
fi
_rodlog_bash_begin() {
  declare -F _rodlog_emit >/dev/null || return 0
  _rodlog_emit begin
}
_rodlog_bash_end() {
  declare -F _rodlog_emit >/dev/null || return 0
  _rodlog_emit end
}
_rodlog_bash_init() {
  [[ $- == *i* ]] || return 0
  declare -p preexec_functions precmd_functions >/dev/null 2>&1 || return 0
  local hook
  local -a before=() after=()
  for hook in "${preexec_functions[@]}"; do
    [[ $hook == _rodlog_bash_begin ]] || before+=("$hook")
  done
  for hook in "${precmd_functions[@]}"; do
    [[ $hook == _rodlog_bash_end ]] || after+=("$hook")
  done
  preexec_functions=("${before[@]}" _rodlog_bash_begin)
  precmd_functions=(_rodlog_bash_end "${after[@]}")
}
_rodlog_bash_init
unset -f _rodlog_bash_init
