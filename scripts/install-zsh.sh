#!/bin/sh
# Install the integration from the current checkout, without replacing .zshrc.
set -eu

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
config="${XDG_CONFIG_HOME:-$HOME/.config}/rodlog"
rc="${ZDOTDIR:-$HOME}/.zshrc"
marker='# rodlog zsh integration'

mkdir -p "$config" "$(dirname "$rc")"
for file in shell-hook.sh rodlog-zle.zsh rodlog-zsh.zsh; do
  install -m 644 "$here/$file" "$config/$file"
done

if ! { [ -f "$rc" ] && grep -Fxq "$marker" "$rc"; }; then
  # Keep the expression literal so the configuration remains relocatable.
  printf '\n%s\n%s\n' "$marker" \
    '[[ -r "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-zsh.zsh" ]] && source "${XDG_CONFIG_HOME:-$HOME/.config}/rodlog/rodlog-zsh.zsh"' >> "$rc"
fi

printf 'Rodlog Zsh integration installed in %s\n' "$rc"
printf 'Start a new Zsh session to activate it.\n'
