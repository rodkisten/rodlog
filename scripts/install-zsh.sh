#!/bin/sh
# Install the integration from the current checkout, without replacing .zshrc.
set -eu

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
config="${XDG_CONFIG_HOME:-$HOME/.config}/rodlog"
rc="${ZDOTDIR:-$HOME}/.zshrc"
marker='# rodlog zsh integration'

mkdir -p "$config" "$(dirname "$rc")"
for file in shell-hook.sh rodlog-zle.zsh rodlog-zsh.zsh rodlog-terminal.zsh; do
  install -m 644 "$here/$file" "$config/$file"
done

if ! { [ -f "$rc" ] && grep -Fxq "$marker" "$rc"; }; then
  # Keep the expression literal so the configuration remains relocatable.
  printf '\n%s\n%s\n' "$marker" \
    '[[ -r "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-zsh.zsh" ]] && source "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-zsh.zsh"' >> "$rc"
fi

# Prepend the terminal bootstrap; the rest of .zshrc runs only in the child.
# Resolve links so we preserve the original dotfiles symlink.
terminal_marker='# rodlog terminal bootstrap'
if ! { [ -f "$rc" ] && grep -Fxq "$terminal_marker" "$rc"; }; then
  target="$rc"
  if [ -L "$target" ]; then
    target=$(realpath "$target")
  fi
  tmp=$(mktemp "$(dirname "$target")/.rodlog-zshrc.XXXXXX")
  trap 'rm -f "$tmp"' EXIT HUP INT TERM
  cp -p "$target" "$tmp"
  {
    printf '%s\n%s\n\n' "$terminal_marker" \
      'if [[ -r "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-terminal.zsh" ]]; then source "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-terminal.zsh"; fi'
    cat "$target"
  } > "$tmp"
  mv "$tmp" "$target"
  trap - EXIT HUP INT TERM
fi

printf 'Rodlog Zsh integration installed in %s\n' "$rc"
printf 'Start a new Zsh session to activate it.\n'
