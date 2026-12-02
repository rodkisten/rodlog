# Carregue após os widgets personalizados do Zsh.
# Preserva o accept-line atual, inclusive wrappers de clean-paste.
rodlog-enable-enter-recovery() {
  [[ -o interactive ]] || return 1
  [[ ${widgets[accept-line]-} == user:_rodlog_accept_line ]] && return 0
  # Nunca recaptura a cadeia após a primeira instalação nesta sessão.
  (( ${_rodlog_enter_installed:-0} )) && return 0
  zle -A accept-line _rodlog_previous_accept_line
  typeset -g _rodlog_enter_installed=1
  zle -N accept-line _rodlog_accept_line
}

_rodlog_accept_line() {
  # Protege contra ciclos introduzidos por wrappers externos.
  if (( ${_rodlog_enter_active:-0} )); then
    zle .accept-line
    return $?
  fi
  local -i _rodlog_enter_active=1
  local corrected first
  # Identifica somente o primeiro token literal, sem avaliar expansões.
  first=${BUFFER%%[[:space:]]*}
  # Respeita aliases, funções e comandos internos existentes.
  if [[ -n $first && $first != *[^a-zA-Z0-9_.-]* ]] && (( ! $+aliases[$first] && ! $+functions[$first] && ! $+builtins[$first] && ! $+reswords[$first] && $+commands[rodlog] && $+commands[rodtui] )) && { [[ $first == git ]] || (( ! $+commands[$first] )); }; then
    if command rodlog shell recover-check "$BUFFER"; then
      # Invalida a área de edição antes de abrir a interface externa.
      zle -I
      # Cancelar preserva o buffer; nunca executa a correção automaticamente.
      if corrected=$(command rodlog shell recover-buffer "$BUFFER"); then
        BUFFER=$corrected
        CURSOR=$#BUFFER
      fi
      zle reset-prompt
      return 0
    fi
  fi
  # Delega ao widget original quando não há correção segura.
  zle _rodlog_previous_accept_line
}

rodlog-disable-enter-recovery() {
  # Não sobrescreve widgets instalados posteriormente por outros plugins.
  [[ ${widgets[accept-line]-} == user:_rodlog_accept_line ]] || return 1
  zle -A _rodlog_previous_accept_line accept-line
  zle -D _rodlog_previous_accept_line
  unset _rodlog_enter_installed
}
