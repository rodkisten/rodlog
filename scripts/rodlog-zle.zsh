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
  local corrected first binary subcommand rest
  # Compound input belongs to the shell parser, not typo recovery.
  # Conservatively bypass even quoted metacharacters to preserve pasted input.
  if [[ -n ${PREBUFFER-} ]]; then
    zle _rodlog_previous_accept_line
    return $?
  fi
  case $BUFFER in
    *$'\n'*|*$'\r'*|*'|'*|*';'*|*'&'*|*'<'*|*'>'*|*'('*|*')'*|*'\'*)
      zle _rodlog_previous_accept_line
      return $?
      ;;
  esac
  # Identifica somente o primeiro token literal, sem avaliar expansões.
  first=${BUFFER%%[[:space:]]*}
  # Fast-path common valid Git commands without starting a process.
  if [[ $first == git ]]; then
    rest=${BUFFER#git}
    rest=${rest#${rest%%[![:space:]]*}}
    subcommand=${rest%%[[:space:]]*}
    case $subcommand in
      ''|-*|add|am|archive|bisect|blame|branch|checkout|cherry-pick|clean|clone|commit|config|diff|fetch|grep|init|log|merge|mv|pull|push|rebase|reflog|remote|reset|restore|revert|rm|show|stash|status|switch|tag|worktree)
        zle _rodlog_previous_accept_line
        return $?
        ;;
    esac
  fi
  # Respeita aliases, funções e comandos internos existentes.
  if [[ -n $first && $first != *[^a-zA-Z0-9_.-]* ]] && (( ! $+aliases[$first] && ! $+functions[$first] && ! $+builtins[$first] && ! $+reswords[$first] && $+commands[rodlog] && $+commands[rodtui] )) && { [[ $first == git ]] || (( ! $+commands[$first] )); }; then
    # Uma única chamada descobre candidatos e abre o seletor, se necessário.
    # Código 3 significa ausência de candidatos; outros erros preservam o buffer.
    local -i recovery_status
    zle -I
    binary="$HOME/.local/bin/rodlog"
    [[ -x $binary ]] || binary=${commands[rodlog]}
    if corrected=$("$binary" shell recover-buffer "$BUFFER"); then
      recovery_status=0
    else
      recovery_status=$?
    fi
    case $recovery_status in
      0)
        BUFFER=$corrected
        CURSOR=$#BUFFER
        zle reset-prompt
        return 0
        ;;
      3)
        # Sem sugestões: restaura o prompt e delega ao widget original.
        zle reset-prompt
        ;;
      *)
        # Cancellation or failure must never execute implicitly.
        zle reset-prompt
        zle -M 'Rodlog: recovery cancelled or failed; command preserved.'
        return 0
        ;;
    esac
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
