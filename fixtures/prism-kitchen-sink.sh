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
printf '%s\n' 'STEP Shell quoting' '$ printf "%s\n" "a | b" && printf "%s" "c d" | cat'

# Test runners and package managers: synthetic, deliberately mixed outcomes.
cat <<'PRISM_TESTS'
STEP Vitest
 RUN  v4.1.0 /workspace
 ✓ src/math.test.ts (2 tests) 4ms
 ❯ src/cart.test.ts (2 tests | 1 failed) 8ms
   × calculates total
 FAIL  src/cart.test.ts > cart > calculates total
AssertionError: expected 3 to be 4
Expected: 4
Received: 3
 ❯ src/cart.test.ts:12:18
 Test Files  1 failed | 1 passed (2)
      Tests  1 failed | 3 passed (4)
STEP Node test
TAP version 13
# Subtest: adds numbers
ok 1 - adds numbers
# Subtest: validates input
not ok 2 - validates input
  ---
  duration_ms: 2.4
  failureType: 'testCodeFailure'
  error: 'Expected values to be strictly equal:'
  code: 'ERR_ASSERTION'
  expected: 4
  actual: 3
  operator: 'strictEqual'
  ...
1..2
# tests 2
# pass 1
# fail 1
STEP Go test
=== RUN   TestAdd
--- PASS: TestAdd (0.01s)
=== RUN   TestCart
    cart_test.go:12: expected 4, got 3
--- FAIL: TestCart (0.02s)
=== RUN   TestOptional
--- SKIP: TestOptional (0.00s)
FAIL
FAIL    example.com/cart    0.030s
ok      example.com/math    0.010s
STEP pnpm install
Scope: all 3 workspace projects
Lockfile is up to date, resolution step is skipped
Packages: +42
Progress: resolved 42, reused 30, downloaded 0, added 0
Progress: resolved 42, reused 30, downloaded 12, added 42, done
dependencies:
+ vite 8.3.8
+ typescript 6.0.0
Done in 1.2s using pnpm v12.0.0
STEP pnpm workspace scripts
> @demo/core@1.0.0 build /workspace/packages/core
> tsc --noEmit
ERR_PNPM_RECURSIVE_RUN_FIRST_FAIL @demo/core@1.0.0 build: exit status 1
STEP npm install
added 42 packages, and audited 43 packages in 2s
3 packages are looking for funding
found 0 vulnerabilities
npm warn deprecated demo-old@1.0.0: use demo-new instead
STEP npm scripts
> demo@1.0.0 test
> node --test
npm error code ELIFECYCLE
npm error command failed
npm error command sh -c node --test
STEP Interleaved Docker tests
#21 [build 1/2] RUN pnpm install
#22 [test 2/2] RUN go test ./...
#21 0.100 Progress: resolved 42, reused 30, downloaded 0, added 0
#22 0.200 === RUN   TestAdd
#21 0.300 Progress: resolved 42, reused 30, downloaded 12, added 42, done
#22 0.400 --- PASS: TestAdd (0.01s)
#21 DONE 1.2s
#22 DONE 1.3s
PRISM_TESTS

printf '%s\n' 'DONE Visual fixture complete'
