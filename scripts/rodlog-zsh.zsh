# Source after the prompt and all ZLE plugins. No installation or network I/O.
_rodlog_zsh_init() {
  emulate -L zsh
  [[ -o interactive ]] || return 0
  (( $+commands[rodlog] )) || return 0

  local directory=${1:A:h}
  if (( ! $+functions[rlog] && ! $+aliases[rlog] )); then
    # The existing shell hook provides explicit wrappers; automatic wrapping
    # remains opt-in through RODLOG_WRAP_COMMANDS.
    source "$directory/shell-hook.sh" || return 1
  fi

  source "$directory/rodlog-zle.zsh" || return 1
  # Smart Enter only edits the buffer. The next Enter executes normally.
  if [[ ${RODLOG_ENTER_RECOVERY:-1} != 0 ]] && (( $+commands[rodtui] )); then
    rodlog-enable-enter-recovery
  fi
  return 0
}

_rodlog_zsh_init "${(%):-%x}"
unfunction _rodlog_zsh_init
