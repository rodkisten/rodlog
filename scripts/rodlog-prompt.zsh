# Rodlog workspace context for Oh My Posh.

[[ -o interactive ]] || return 0

autoload -Uz add-zsh-hook
zmodload zsh/datetime

typeset -gA _rodlog_prompt_labels
typeset -gA _rodlog_prompt_colors
typeset -gA _rodlog_prompt_times

typeset -gx RODLOG_PROMPT_CONTEXT=""
typeset -gx RODLOG_PROMPT_COLOR="#9278D8"

_rodlog_prompt_refresh() {
  emulate -L zsh
  setopt extendedglob

  local directory="$PWD"
  local binary="$HOME/.local/bin/rodlog"
  local label color
  local -i now=${EPOCHSECONDS:-0}
  local -i cached=${_rodlog_prompt_times[$directory]:-0}
  local -i ttl=30

  if [[ ! -x "$binary" ]]; then
    RODLOG_PROMPT_CONTEXT=""
    RODLOG_PROMPT_COLOR="#9278D8"
    return 0
  fi

  if (( cached > 0 && now - cached < ttl )); then
    RODLOG_PROMPT_CONTEXT="${_rodlog_prompt_labels[$directory]}"
    RODLOG_PROMPT_COLOR="${_rodlog_prompt_colors[$directory]}"
    return 0
  fi

  if ! label=$(
    command timeout 1s \
      "$binary" context --prompt --cwd "$directory" \
      2>/dev/null
  ); then
    RODLOG_PROMPT_CONTEXT=""
    RODLOG_PROMPT_COLOR="#9278D8"
    return 0
  fi

  color="#9278D8"

  if [[ -n "$label" ]]; then
    color=$(
      command timeout 1s \
        "$binary" context --color --cwd "$directory" \
        2>/dev/null
    ) || color="#9278D8"
  fi

  if [[ ${#color} != 7 || "$color" != \#[[:xdigit:]]## ]]; then
    color="#9278D8"
  fi

  if (( ${#_rodlog_prompt_labels} >= 256 )); then
    _rodlog_prompt_labels=()
    _rodlog_prompt_colors=()
    _rodlog_prompt_times=()
  fi

  _rodlog_prompt_labels[$directory]="$label"
  _rodlog_prompt_colors[$directory]="$color"
  _rodlog_prompt_times[$directory]="$now"

  RODLOG_PROMPT_CONTEXT="$label"
  RODLOG_PROMPT_COLOR="$color"

  return 0
}

rodlog_prompt_refresh() {
  _rodlog_prompt_labels=()
  _rodlog_prompt_colors=()
  _rodlog_prompt_times=()

  _rodlog_prompt_refresh
}

add-zsh-hook -d chpwd _rodlog_prompt_refresh 2>/dev/null || true
add-zsh-hook chpwd _rodlog_prompt_refresh

_rodlog_prompt_refresh
