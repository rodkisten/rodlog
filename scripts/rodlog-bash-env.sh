# Non-interactive Bash initialization.
# Preserve the existing startup file and shell options.

if [[ -n ${RODLOG_PREVIOUS_BASH_ENV:-} ]] &&
   [[ $RODLOG_PREVIOUS_BASH_ENV != "${BASH_SOURCE[0]}" ]] &&
   [[ -r $RODLOG_PREVIOUS_BASH_ENV ]]; then
  source "$RODLOG_PREVIOUS_BASH_ENV"
fi

if [[ ${RODLOG_TERMINAL_ACTIVE:-} == 1 ]]; then
  _rodlog_env_dir=${BASH_SOURCE[0]%/*}

  if [[ -r $_rodlog_env_dir/rodlog-context.sh ]]; then
    source "$_rodlog_env_dir/rodlog-context.sh"
  fi

  if [[ -r "$_rodlog_env_dir/rodlog-step-event.sh" ]]; then
    source "$_rodlog_env_dir/rodlog-step-event.sh"
  fi

  if [[ -r $_rodlog_env_dir/rodlog-step.sh ]]; then
    source "$_rodlog_env_dir/rodlog-step.sh"
  fi

  if [[ -r $_rodlog_env_dir/rodlog-directory.sh ]]; then
    source "$_rodlog_env_dir/rodlog-directory.sh"
  fi

  if [[ ${RODLOG_CUSTOM_HEADINGS:-1} == 1 ]] &&
     [[ -r $_rodlog_env_dir/rodlog-heading.sh ]]; then
    source "$_rodlog_env_dir/rodlog-heading.sh"
  fi

  unset _rodlog_env_dir
fi
