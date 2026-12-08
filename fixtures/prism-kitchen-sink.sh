#!/usr/bin/env bash
# Synthetic visual fixture; does not install or deploy anything.
printf '%s\n' 'STEP Installing dependencies' 'Downloading vite (4.2MiB)' 'Downloading typescript (2.1MiB)' 'Downloading vite (4.2MiB)' 'Downloaded vite' 'Downloaded typescript' 'DONE Dependencies installed (1.2s)' 'INFO Starting compilation' 'DEBUG Resolving modules' 'WARN Deprecated dependency' 'SUCCESS Cache restored' '$ pnpm --filter core build && go test ./...' '$ printf "%s" "a | b" | cat' 'STEP Running tests' '--- PASS: TestExample (0.01s)' 'PASS Unit tests (2s)' 'src/index.ts(24,8): error TS2322: Type '\''string'\'' is not assignable to type '\''number'\''.' 'main.go:12:5: undefined: missing' 'ERROR Compilation failed' 'FAIL Production build (3s)'
printf '%s\n' '{"status":"ok","count":42,"enabled":true}' '{' '  "project": "prism",' '  "nested": {"ok": true}' '}' '[{"name":"vite","version":"8"},{"name":"typescript","version":"6"}]'
printf '\033[32mExisting ANSI preserved\033[0m\n'

# Additional synthetic adapter and layout cases.
printf '%s\n' 'STEP Rust compiler' 'error[E0308]: mismatched types' ' --> src/main.rs:4:18' '  |' '4 |     let n: u32 = "text";' '  |            ---   ^^^^^^ expected u32, found &str' '  |            |' '  |            expected due to this' 'error: could not compile demo (bin "demo") due to 1 previous error'
printf '%s\n' 'STEP Python traceback' 'Traceback (most recent call last):' '  File "demo.py", line 4, in <module>' '    int("text")' "ValueError: invalid literal for int() with base 10: 'text'"
printf '%s\n' 'STEP Docker build' '#12 [build 2/3] RUN pnpm --filter core build' '#12 0.455 Downloading uvloop (4.2MiB)' '#12 0.456 Downloading pydantic-core (2.1MiB)' '#12 0.864 Downloaded uvloop' '#12 0.865 Downloaded pydantic-core' '#12 DONE 1.2s'
printf '%s\n' 'STEP Unicode and structured data' 'INFO Jardim 🌻 · café · 日本語' '{"message":"café 🌻","nested":{"enabled":true},"id":9007199254740993}' '[{"name":"one","value":1},{"name":"two","extra":true}]' '[' '  {"name":"vite","version":"8"},' '  {"name":"typescript","version":"6"}' ']'
printf '%s\n' 'STEP Shell quoting' '$ printf "%s\n" "a | b" && printf "%s" "c d" | cat' 'DONE Visual fixture complete'
