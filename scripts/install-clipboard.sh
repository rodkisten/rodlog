#!/usr/bin/env bash
set -Eeuo pipefail

BIN="${RODLOG_BIN_DIR:-$HOME/.local/bin}"
RODLOG="$BIN/rodlog"
CW="$BIN/cw"

STATE="${XDG_STATE_HOME:-$HOME/.local/state}"
STATE="$STATE/rodlog/clipboard"

mkdir -p "$STATE"
chmod 700 "$STATE"

BACKUP="$STATE/cw.original"

if [[ "${1:-}" == "--rollback" ]]; then
  if [[ ! -e "$BACKUP" && ! -L "$BACKUP" ]]; then
    printf 'No clipboard backup found\n' >&2
    exit 1
  fi

  TMP="$CW.rollback.$$"

  trap 'rm -f "$TMP"' EXIT

  cp -a "$BACKUP" "$TMP"
  mv -Tf "$TMP" "$CW"

  printf 'PASS: original cw restored\n'
  exit 0
fi

test -x "$RODLOG"

if [[ -L "$CW" ]] &&
  [[ "$(readlink -f "$CW")" == \
     "$(readlink -f "$RODLOG")" ]]
then
  printf 'PASS: cw already uses Rodlog\n'
  exit 0
fi

if [[ -e "$CW" || -L "$CW" ]]; then
  if [[ ! -e "$BACKUP" && ! -L "$BACKUP" ]]; then
    cp -a "$CW" "$BACKUP"
  fi
fi

TMP="$CW.new.$$"

trap 'rm -f "$TMP"' EXIT

ln -s rodlog "$TMP"

mv -Tf "$TMP" "$CW"

if ! printf 'PASS' |
  "$CW" --print |
  grep -qx PASS
then
  if [[ -e "$BACKUP" || -L "$BACKUP" ]]; then
    cp -a "$BACKUP" "$TMP"
    mv -Tf "$TMP" "$CW"
  else
    rm -f "$CW"
  fi

  printf 'Clipboard migration failed\n' >&2
  exit 1
fi

printf 'PASS: native cw installed\n'
