# Source after bash-preexec and prompt configuration.
_rodlog_bash_begin() {
  [[ -t 1 && -t 2 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 ]] || return 0
  (( BASH_SUBSHELL == 0 )) || return 0
  [[ ${RODLOG_TERMINAL_ACTIVE:-} == 1 && -n ${RODLOG_TERMINAL_MARKER:-} ]] || return 0
  printf '\033]777;rodlog;%s;begin\007' "$RODLOG_TERMINAL_MARKER"
}
_rodlog_bash_end() {
  [[ -t 1 && -t 2 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 ]] || return 0
  (( BASH_SUBSHELL == 0 )) || return 0
  [[ ${RODLOG_TERMINAL_ACTIVE:-} == 1 && -n ${RODLOG_TERMINAL_MARKER:-} ]] || return 0
  printf '\033]777;rodlog;%s;end\007' "$RODLOG_TERMINAL_MARKER"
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
