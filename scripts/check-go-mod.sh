#!/usr/bin/env bash

set -Eeuo pipefail

ROOT=$(
  builtin cd "$(dirname "${BASH_SOURCE[0]}")/.." &&
    builtin pwd
)

cd "$ROOT"

TMP=$(mktemp -d)

trap 'rm -rf "$TMP"' EXIT

cp go.mod "$TMP/go.mod"
cp go.sum "$TMP/go.sum"

go mod tidy -diff

cmp go.mod "$TMP/go.mod"
cmp go.sum "$TMP/go.sum"

builtin printf 'PASS: Go module metadata is canonical\n'
