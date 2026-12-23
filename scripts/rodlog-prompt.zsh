# Shared Rodlog workspace palette for Oh My Posh.

[[ -o interactive ]] || return 0

autoload -Uz add-zsh-hook
zmodload zsh/datetime

typeset -gA _rodlog_prompt_cache
typeset -gA _rodlog_prompt_times

typeset -gx RODLOG_PROMPT_CONTEXT=""
typeset -gx RODLOG_PROMPT_PROJECT=""
typeset -gx RODLOG_PROMPT_WORKSPACE=""
typeset -gx RODLOG_PROMPT_COLOR="#303442"
typeset -gx RODLOG_PROMPT_MUTED="#303442"

_rodlog_prompt_apply() {
  emulate -L zsh

  local record="$1"
  local -a parts

  parts=("${(@s:|:)record}")

  RODLOG_PROMPT_PROJECT="${parts[1]:-}"
  RODLOG_PROMPT_WORKSPACE="${parts[2]:-}"
  RODLOG_PROMPT_COLOR="${parts[3]:-#303442}"
  RODLOG_PROMPT_MUTED="${parts[4]:-#303442}"

  RODLOG_PROMPT_CONTEXT="$RODLOG_PROMPT_PROJECT"

  if [[ -n "$RODLOG_PROMPT_WORKSPACE" ]]; then
    RODLOG_PROMPT_CONTEXT+=" / $RODLOG_PROMPT_WORKSPACE"
  fi

  return 0
}

_rodlog_prompt_refresh() {
  emulate -L zsh

  local directory="$PWD"
  local binary="$HOME/.local/bin/rodlog"
  local record

  local -i now=${EPOCHSECONDS:-0}
  local -i cached=${_rodlog_prompt_times[$directory]:-0}

  if (( cached > 0 && now - cached < 30 )); then
    _rodlog_prompt_apply \
      "${_rodlog_prompt_cache[$directory]}"

    return 0
  fi

  if [[ ! -x "$binary" ]]; then
    _rodlog_prompt_apply '||#303442|#303442'
    return 0
  fi

  if ! record=$(
    command timeout 1s \
      "$binary" context --segments \
      --cwd "$directory" 2>/dev/null
  ); then
    _rodlog_prompt_apply '||#303442|#303442'
    return 0
  fi

  if (( ${#_rodlog_prompt_cache} >= 256 )); then
    _rodlog_prompt_cache=()
    _rodlog_prompt_times=()
  fi

  _rodlog_prompt_cache[$directory]="$record"
  _rodlog_prompt_times[$directory]="$now"

  _rodlog_prompt_apply "$record"
}

rodlog_prompt_refresh() {
  _rodlog_prompt_cache=()
  _rodlog_prompt_times=()

  _rodlog_prompt_refresh
}

add-zsh-hook -d chpwd _rodlog_prompt_refresh \
  2>/dev/null || true

add-zsh-hook chpwd _rodlog_prompt_refresh

_rodlog_prompt_refresh
