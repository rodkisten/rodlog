# Session-local clipboard capture policy.
# Never evaluate command text.

_rodlog_recall_event() {
  [[ -t 1 && -t 2 &&
     ${RODLOG_MACHINE_OUTPUT:-0} != 1 ]] || return 0
  (( ZSH_SUBSHELL == 0 )) || return 0
  [[ -n ${RODLOG_TERMINAL_MARKER:-} ]] ||
    return 0

  printf '\033]777;rodlog;%s;cwd;recall:%s\007' \
    "$RODLOG_TERMINAL_MARKER" "$1"
}

_rodlog_recall_excluded() {
  emulate -L zsh

  local command_text=${1:-}
  local -a words

  [[ -n $command_text ]] || return 0

  words=( ${(z)command_text} )

  local first=${words[1]:-}
  local second=${words[2]:-}

  # Remove common execution wrappers without
  # expanding or executing their arguments.
  while [[ $first == command ||
           $first == builtin ||
           $first == exec ||
           $first == noglob ]]; do
    shift words
    first=${words[1]:-}
    second=${words[2]:-}
  done

  first=${first:t}

  case "$first" in
    cw|copy|cr|rodlog_cw|rodlog_recover_copy)
      return 0
      ;;
    rodlog|orb)
      [[ $second == clipboard ]] && return 0
      ;;
    vim|vi|nvim|nano|emacs|htop|top|btop)
      return 0
      ;;
    less|more|man|fzf|ssh|tmux|screen)
      return 0
      ;;
    passwd|sudo|su|gpg|pinentry)
      return 0
      ;;
    read|vared|secret-tool|op)
      return 0
      ;;
  esac

  # Explicit per-command opt-out.
  [[ ${RODLOG_RECALL_SKIP:-0} == 1 ]] &&
    return 0

  return 1
}
