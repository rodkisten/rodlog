# Source after the prompt and all ZLE plugins. No installation or network I/O.
_rodlog_zsh_init() {
  emulate -L zsh
  [[ -o interactive ]] || return 0
  if [[ -n ${RODLOG_TERMINAL_MARKER:-} && ${RODLOG_TERMINAL_ACTIVE:-} == 1 ]]; then
    typeset -gx RODLOG_TERMINAL_OWNER=$$
    autoload -Uz add-zsh-hook
    add-zsh-hook preexec _rodlog_terminal_begin
    add-zsh-hook precmd _rodlog_terminal_end
    # Emit the boundary before prompt plugins print their output.
    precmd_functions=( _rodlog_terminal_end ${precmd_functions:#_rodlog_terminal_end} )
    preexec_functions=( _rodlog_terminal_begin ${preexec_functions:#_rodlog_terminal_begin} )
  fi
  (( $+commands[rodlog] )) || return 0

  local directory=${1:A:h}

  if [[ -r "$directory/rodlog-recall.zsh" ]]; then
    source "$directory/rodlog-recall.zsh"
  fi

  if [[ -r "$directory/rodlog-context.sh" ]]; then
    source "$directory/rodlog-context.sh"
  fi

  if [[ ${RODLOG_TERMINAL_ACTIVE:-} == 1 ]]; then
    if [[ -r "$directory/rodlog-bash-env.sh" ]]; then
      if [[ ${BASH_ENV:-} != "$directory/rodlog-bash-env.sh" ]]; then
        typeset -gx RODLOG_PREVIOUS_BASH_ENV="${BASH_ENV:-}"
        typeset -gx BASH_ENV="$directory/rodlog-bash-env.sh"
      fi
    fi
  fi

  if [[ -r "$directory/rodlog-step-event.sh" ]]; then
    source "$directory/rodlog-step-event.sh"
  fi

  if [[ -r "$directory/rodlog-step.sh" ]]; then
    source "$directory/rodlog-step.sh"
  fi

  if [[ -r "$directory/rodlog-capture.sh" ]]; then
    source "$directory/rodlog-capture.sh" || return 1
  fi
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

# These OSC boundaries are consumed by the active session filter, not printed.
_rodlog_terminal_begin() {
  local command_text=${1:-}

  [[ -t 1 && -t 2 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 ]] || return 0
  (( ZSH_SUBSHELL == 0 )) || return 0

  printf '\033]777;rodlog;%s;begin\007' "$RODLOG_TERMINAL_MARKER"

  if (( $+functions[_rodlog_recall_excluded] )); then
    if _rodlog_recall_excluded "$command_text"; then
      _rodlog_recall_event exclude
    fi
  fi

  if (( $+functions[rodlog_context] )); then
    rodlog_context
  fi
}
_rodlog_terminal_end() {

  local command_status=$?
  [[ -t 1 && -t 2 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 ]] || return 0
  (( ZSH_SUBSHELL == 0 )) || return 0

  if (( $+functions[_rodlog_recall_event] )); then
    _rodlog_recall_event "exit:$command_status"
  fi

  printf '\033]777;rodlog;%s;end\007' "$RODLOG_TERMINAL_MARKER"
  return 0
}

_rodlog_zsh_init "${(%):-%x}"
unfunction _rodlog_zsh_init


# Rodlog recall prompt policy.
# Keep partial-line prompt padding out of captured output.
# Apply outside emulate -L so the option survives initialization.
if [[ -o interactive &&
      ${RODLOG_TERMINAL_ACTIVE:-0} == 1 &&
      ${RODLOG_RECALL:-1} != 0 &&
      -n ${RODLOG_RECALL_SOCKET:-} ]]; then
  unsetopt PROMPT_SP
  PROMPT_EOL_MARK=''
fi
