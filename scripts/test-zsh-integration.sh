#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/config" ZDOTDIR="$tmp/zdot"
mkdir -p "$HOME" "$ZDOTDIR" "$tmp/bin"
printf '# existing config\n' > "$ZDOTDIR/.zshrc"
sh "$here/install-zsh.sh"
# Simulate the user's disabled loader and bootstrap, then repair them.
sed -i '/^\[\[ -r .*rodlog-zsh\.zsh/s/^/# /; /^if \[\[ -r .*rodlog-terminal\.zsh/s/^/#/' "$ZDOTDIR/.zshrc"
printf '# unrelated disabled hook\n' >> "$ZDOTDIR/.zshrc"
sh "$here/install-zsh.sh"
cp "$ZDOTDIR/.zshrc" "$tmp/once"
sh "$here/install-zsh.sh"
cmp "$tmp/once" "$ZDOTDIR/.zshrc"
grep -Fxq '# unrelated disabled hook' "$ZDOTDIR/.zshrc"
grep -Eq '^\[\[ -r .*rodlog-zsh\.zsh' "$ZDOTDIR/.zshrc"
test "$(grep -Fc '# rodlog zsh integration' "$ZDOTDIR/.zshrc")" -eq 1
test "$(grep -Fc '# rodlog terminal bootstrap' "$ZDOTDIR/.zshrc")" -eq 1
head -n 1 "$ZDOTDIR/.zshrc" | grep -Fxq '# rodlog terminal bootstrap'
grep -Fxq '# existing config' "$ZDOTDIR/.zshrc"

cat > "$tmp/bin/rodlog" <<'SH'
#!/bin/sh
printf '%s\n' "$@" > "$RODLOG_CAPTURE"
if [ "${1:-}" = shell ]; then
  [ "${RECOVERY_STATUS:-3}" != 0 ] || printf "git status"
  exit "${RECOVERY_STATUS:-3}"
fi
exit 17
SH
printf '#!/bin/sh\nexit 0\n' > "$tmp/bin/rodtui"
chmod +x "$tmp/bin/"*
export PATH="$tmp/bin:$PATH" RODLOG_CAPTURE="$tmp/args"
unset RODLOG_WRAP_COMMANDS RODLOG_ENTER_RECOVERY

zsh -fi -c '
  set -e
  existing_accept() { zle .accept-line; }
  zle -N accept-line existing_accept
  source "$ZDOTDIR/.zshrc"
  source "$ZDOTDIR/.zshrc"
  [[ ${widgets[accept-line]} == user:_rodlog_accept_line ]]
  [[ ${widgets[_rodlog_previous_accept_line]} == user:existing_accept ]]
  if rlog printf "%s" "two words"; then exit 1; else [[ $? == 17 ]]; fi
  rodlog-disable-enter-recovery
  [[ ${widgets[accept-line]} == user:existing_accept ]]
'
grep -Fxq 'exec' "$RODLOG_CAPTURE"
grep -Fxq 'two words' "$RODLOG_CAPTURE"

RODLOG_ENTER_RECOVERY=0 zsh -fi -c '
  set -e
  source "$ZDOTDIR/.zshrc"
  [[ ${widgets[accept-line]} != user:_rodlog_accept_line ]]
  (( $+functions[rlog] ))
  (( $+functions[rodlog_capture] ))
  (( $+functions[rodlog_recover] ))
  export XDG_STATE_HOME="$HOME/state"
  printf "capture smoke\n" | rodlog_capture >/dev/null
  [[ $(rodlog_recover --latest) == "capture smoke" ]]
'

# Mock only the widget boundary to exercise all recovery exit paths safely.
zsh -fi -c '
  set -e
  source "$ZDOTDIR/.zshrc"
  zle() {
    if [[ $1 == _rodlog_previous_accept_line ]]; then
      delegated=1
    fi
    return 0
  }
  # Common valid Git commands must never launch the recovery executable.
  : > "$RODLOG_CAPTURE"
  for valid in "git status" "git   diff" "git -C /tmp status" "git" "git push"; do
    BUFFER=$valid
    delegated=0
    _rodlog_accept_line
    [[ $delegated == 1 && ! -s $RODLOG_CAPTURE ]]
  done
  # Compound input must bypass recovery even with an unknown Git verb.
  for compound in "git sttaus | cat" "git sttaus; echo ok" "git sttaus && echo ok" "git sttaus > /tmp/out" "git sttaus <<EOF" "git sttaus (x)" "git sttaus"$'\''\n'\''"echo ok" "git sttaus"$'\''\x5c'\''; do
    : > "$RODLOG_CAPTURE"
    printf "Checking compound: %q\n" "$compound"
    BUFFER=$compound
    delegated=0
    _rodlog_accept_line
    [[ $delegated == 1 && $BUFFER == "$compound" && ! -s $RODLOG_CAPTURE ]]
  done
  for recovery in 0 3 17; do
    BUFFER="git sttaus"
    delegated=0
    export RECOVERY_STATUS=$recovery
    _rodlog_accept_line
    case $recovery in
      0) [[ $BUFFER == "git status" && $delegated == 0 ]] ;;
      3) [[ $BUFFER == "git sttaus" && $delegated == 1 ]] ;;
      17) [[ $BUFFER == "git sttaus" && $delegated == 0 ]] ;;
    esac
  done
'

# A non-interactive shell must not acquire aliases, functions or widgets.
zsh -f -c 'source "$ZDOTDIR/.zshrc"; (( ! $+functions[rlog] ))'
printf 'Zsh integration checks passed\n'
