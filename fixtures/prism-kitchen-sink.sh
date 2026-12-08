#!/usr/bin/env bash
# Synthetic visual fixture; does not install or deploy anything.
printf '%s\n' 'STEP Installing dependencies' 'Downloading vite (4.2MiB)' 'Downloading typescript (2.1MiB)' 'Downloading vite (4.2MiB)' 'Downloaded vite' 'Downloaded typescript' 'DONE Dependencies installed (1.2s)' 'INFO Starting compilation' 'DEBUG Resolving modules' 'WARN Deprecated dependency' 'SUCCESS Cache restored' '$ pnpm --filter core build && go test ./...' '$ printf "%s" "a | b" | cat' 'STEP Running tests' '--- PASS: TestExample (0.01s)' 'PASS Unit tests (2s)' 'src/index.ts(24,8): error TS2322: Type '\''string'\'' is not assignable to type '\''number'\''.' 'main.go:12:5: undefined: missing' 'ERROR Compilation failed' 'FAIL Production build (3s)'
printf '%s\n' '{"status":"ok","count":42,"enabled":true}' '{' '  "project": "prism",' '  "nested": {"ok": true}' '}' '[{"name":"vite","version":"8"},{"name":"typescript","version":"6"}]'
printf '\033[32mExisting ANSI preserved\033[0m\n'
