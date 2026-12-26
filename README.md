# 🌈 rodlog

> **One stream. Many tools. Beautiful diagnostics.** ✨

A fast Go-powered streaming syntax & semantic highlighter for **npm 📦, TypeScript 🟦, gcloud ☁️, Wrangler ⚡, Docker 🐳, Vitest 🧪 and Node.js**.

## 🚀 Quick start

```bash
go mod download
go test -race ./...
go build -o rodlog ./cmd/rodlog

# Built-in themes: default | tokyo-night | dracula | catppuccin | github-dark | nord
npm run build 2>&1 | ./rodlog --color=always --theme=tokyo-night
./rodlog exec --color=always --theme=dracula -- npx tsc --noEmit
# Lossless enriched TypeScript diagnostics for Docker/BuildKit transport:
./rodlog tsc --transport=jsonl -p tsconfig.json

# Generate the huge BuildKit fixture from real Compiler API diagnostics:
scripts/build-docker-typescript-fixture.sh \
  ./rodlog \
  testdata/typescript-intelligence/tsconfig.json \
  /tmp/rodlog-docker-typescript.log
./rodlog themes
./rodlog init-config > ~/.config/rodlog/config.toml
```

## Zsh integration

From the Rodlog checkout, after installing the binary on PATH:

```sh
sh scripts/install-zsh.sh
```

Start a new Zsh session. The installer copies hooks into the XDG config
directory, prepends the terminal bootstrap, and appends the ZLE loader.
Re-running it updates and repairs commented canonical hooks without duplicating either entry. The PTY selects only binaries supporting the v2 protocol; use `RODLOG_TERMINAL_BINARY=/absolute/path/to/rodlog` for an explicit binary. Restart the full SSH session after updating.

On Linux with util-linux `script`, Rodlog automatically sits between the Zsh
PTY and the visible terminal. All terminal-bound stdout and stderr pass through
its semantic highlighter without wrapping or rewriting individual commands.
Unknown text, pre-colored lines, control sequences, alternate-screen content,
long lines and partial output are forwarded as-is; redirected output and
pipeline payloads never enter the filter. Nested subshells, shell scripts and functions share the same PTY; stdout/stderr are combined only at terminal display, while shell redirections and pipeline semantics stay native. No transcript is stored. The terminal
stream adds SGR colors only, not diagnostic cards or summaries. A centered,
dimmed dotted Rodlog pill appears once at the end of an enhanced command, before the next prompt (when safe to insert). Raw and unrecognized commands have no pill. Set
`RODLOG_TERMINAL_PILL=0` before starting Zsh to hide the pill without disabling
highlighting. Set
`RODLOG_TERMINAL=0` before starting Zsh to bypass it; unsupported systems and
older Rodlog binaries keep the regular shell.

- `rlog pnpm build`, `rlog go test ./...`, `rlog docker build .`: streaming diagnostics.
- `rlog-raw` and `rlog-color`: raw and forced-color variants.
- Smart Enter uses Rodtui when available. Accepting a suggestion edits the
  buffer; a second Enter is required for execution.
- Set `RODLOG_ENTER_RECOVERY=0` before sourcing to disable Smart Enter on startup,
  or run `rodlog-disable-enter-recovery` in the current session.
- Existing commands, pipelines and clipboard functions are untouched by default.
- Alternatively, source `scripts/rodlog-zsh.zsh` after all ZLE plugins.

## 🎨 Configurable Highlighting Flags

- `--theme`: `default`, `tokyo-night`, `dracula`, `catppuccin`, `github-dark`, `nord`
- `--syntax-style`: Any Chroma style (`monokai`, `tokyonight-night`, `dracula`, `catppuccin-mocha`, `github-dark`, `nord`, etc.)
- `--syntax-profile`: `auto|truecolor|ansi256|ansi16`
- `--syntax-lexer`: Force a specific Chroma lexer (`json`, `yaml`, `toml`, `bash`, `dockerfile`, `typescript`, `go`, `python`, `sql`, `diff`)
- `--highlight-code`, `--highlight-location`, `--highlight-url`, `--highlight-error`, `--highlight-warning`, `--highlight-success`, `--highlight-duration`, `--highlight-cli`
- `--card-width` (`24..160`) and `--card-border` (`rounded|normal|none`)


## 🐳 TypeScript intelligence inside Docker / BuildKit

`rodlog tsc` can expose its Compiler API diagnostics as a lossless JSONL transport:

```bash
rodlog tsc --transport=jsonl -p tsconfig.json
```

Each line is the enriched `Diagnostic` object itself, including related declarations,
signatures, focused parameters/properties/constraints, and documentation when available.
When these lines appear inside BuildKit output, an outer rodlog process recognizes the
embedded `tool: "typescript"` diagnostic and delegates it to the canonical TypeScript
renderer. Docker is responsible only for hierarchy and indentation.

This makes the intended nested pipeline:

```text
Docker → pnpm → rodlog tsc --transport=jsonl → TypeScript Intelligence
                                             ↓
                                  canonical terminal renderer
```


### Generated Docker torture fixture

The Docker + TypeScript torture fixture is generated from the real TypeScript
intelligence adapter instead of being hand-maintained:

```bash
scripts/build-docker-typescript-fixture.sh \
  ./rodlog \
  testdata/typescript-intelligence/tsconfig.json \
  /tmp/rodlog-docker-typescript.log

./rodlog \
  --color=always \
  --theme=tokyo-night \
  --syntax-profile=truecolor \
  --mode=transform \
  --tool=auto \
  --detail=normal \
  --symbols=unicode \
  < /tmp/rodlog-docker-typescript.log
```

This fixture transports every enriched diagnostic from the Compiler API through
a BuildKit-shaped stream. It is intentionally large and acts as a visual and
semantic regression test for nested TypeScript diagnostics.


## 💡 TypeScript Quick Fix previews

The TypeScript Intelligence adapter also asks the TypeScript Language Service for
code-fix actions. Fixes are **preview-only**: rodlog never edits source files in this
mode.

A diagnostic may include:

```text
✦ Quick fix: Change spelling to 'toUpperCase'
  ⌖ src/errors-fixes.ts:3:24
  - toUppercase
  + toUpperCase
```

The same `fixes` data is preserved by `--transport=jsonl`, so a TypeScript
diagnostic crossing Docker/BuildKit keeps its Language Service suggestions and edit
preview.

Applying fixes is always explicit:

```bash
# Preview only. This remains the default and never writes files.
rodlog tsc -p tsconfig.json --fix=preview

# Apply only guarded project-local fixes. Broad `any`, index-signature escapes,
# outside-project edits, oversized edits, and overlapping edits are rejected.
rodlog tsc -p tsconfig.json --fix=all-safe

# Apply an exact TypeScript Language Service fixName or fixId.
rodlog tsc -p tsconfig.json --fix=spelling
```

Writes are performed atomically. After applying edits, rodlog reruns the TypeScript
intelligence adapter from a fresh compiler snapshot and renders the remaining diagnostics.
`--transport=jsonl` is deliberately read-only and cannot be combined with an applying
fix mode.

### Experimental dedicated control plane

Set `RODLOG_CONTROL_ENABLED=1` before launching a new
interactive Rodlog terminal session to enable shadow mode.

The private Unix datagram endpoint receives validated
directory and step-result metadata. Existing OSC events
remain authoritative for rendering. Datagram delivery is
best effort; startup races, saturation and receiver
unavailability must not interrupt shell commands.

No datagram is written to stdout or stderr by the emitter.
The experimental descriptor transport remains available
for explicit callers. Shadow mode is disabled by default.
