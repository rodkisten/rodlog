# 🦫 Rodlog matching engine

The `matching` Go package implements unrestricted Damerau-Levenshtein edit
distance, prefix affinity, QWERTY proximity, source confidence and optional
caller-provided frequency.

## Weights

- Edit similarity: 40%
- Prefix: 20%
- Context/source confidence: 20%
- Keyboard proximity: 10%
- Optional frequency: 10%

These are initial heuristic weights, not benchmark-derived or learned weights.
No terminal history is collected or persisted. When frequency is unavailable,
the signal stays zero. Source confidence is derived from existing help files,
completion caches and curated references.

## Integration

`cmd/rodlog/shell_matching.go` ranks the subcommands returned by
`rodlog shell recover-choices TOOL TYPO` using the engine. The JSON
response format is unchanged (version 1), preserving Rodtui clients.
Completion-only candidates use the same ranking and are no longer limited
before sorting.

The automatic single correction remains deliberately conservative until
confidence and ambiguity thresholds are evaluated. The suggestion engine
does not execute commands or shell completion scripts.

## Test

```sh
go test ./...
go test ./matching -bench=. -benchmem
```

Future work: tune ranking against a typo corpus, expose score diagnostics
without breaking the public response and add an opt-in source of frequency.

## Candidate discovery

Help, curated references and completion caches are merged before ranking. Git fallback includes checkout, switch, restore and common history operations. Single corrections consult the same ranked inventory first, while retaining the conservative ambiguity guard.

## Ranking performance

Each candidate is scored once per ranking operation. The distance matrix uses contiguous backing storage instead of allocating each row separately. Benchmark results must be measured on the target machine.

## Single correction policy

Commands, flags and subcommands using nearestCommand now share matching.Suggest. Exact matches suppress correction; duplicates are ignored. Minimum score .46, minimum lead .12, at most one edit for short words and two for words of seven or more runes. These are heuristic scores, not calibrated probabilities. No automatic execution is introduced.

## Git candidate isolation

Git uses a conservative known-command allowlist for help and native diagnostic candidates. Untyped Git completion subcommand entries are bypassed, including existing caches; flag completion is unchanged. This intentionally excludes custom aliases and external Git commands until typed inventory is available. Native suggestions are literal validated names and pass the shared typo guard. No command is executed.

## Dynamic Git provider

Git inventory uses `git --list-cmds=main,others,alias` with a 350 ms timeout. Names come from Git; existing metadata supplies descriptions only. Empty or failed discovery falls back to the known-command allowlist. No alias or discovered command is executed. Inventory caching and other providers remain future work.

## Shared provider transport

Native providers implement inventoryProvider. The shared transport bounds stdout during collection (256 KiB), sets a 350 ms context deadline and a bounded pipe wait. Git is the first consumer. Persistent caching is intentionally deferred until scope keys account for repository-local aliases and PATH changes.

## Additional native providers

Go help, Cargo --list, Docker --help and pnpm --help use the bounded transport. Go and Cargo parse explicit command sections; Docker and pnpm reuse the help parser. Successful discovery bypasses untyped completion entries and merges curated metadata. Failed or unsupported output retains existing fallback. No persistent cache is introduced. Help formats vary by version and locale; fixtures are not live integration tests.

## Inventory cache v1

Successful bounded discovery output is cached for 30 seconds under the user cache directory, isolated by executable path/mtime, arguments, working directory and selected environment variables. Writes use private temporary files and atomic rename. Inline Git config bypasses caching. Set `RODLOG_INVENTORY_CACHE=off` to disable. Config file edits and extension installation can remain stale until TTL expires; cache cleanup and typed argument/flag registry are pending.

## Typed recovery candidates (foundation)

The v1 command choice gains an optional `kind` field. Subcommand discovery labels its results `subcommand`; the enum reserves command, alias, flag, argument and value for future producers. Existing fields remain unchanged. Alias-specific classification and nested argument discovery are not yet implemented. Consumers that reject unknown fields must update before consuming the extended payload.

## Alias classification and cache housekeeping

Git aliases are classified using a separate bounded native alias inventory. Failed discovery leaves candidates as subcommands. Cache writes opportunistically inspect up to 128 directory entries and remove regular SHA-256-named JSON files older than 24 hours; this is best-effort, not a full sweep. The 30-second validity TTL is unchanged.

## Optional Rodtui selection

`rodlog shell recover-select git chekotu` launches the installed Rodtui choose component and emits the original selected candidate as JSON. The adapter checks both index and label, accepts only literal two-token candidates, and never executes a selection. Cancellation or unavailable Rodtui returns nonzero; `recover-choices` remains available. ZLE insertion and nested paths are not yet connected.

## Zsh buffer recovery

Use `rodlog shell recover-buffer 'git chekotu develop'` to select a correction and receive the original command with only the literal subcommand span replaced. Complex shell syntax, redirections and multiline input are rejected. The opt-in ZLE widget below can be sourced in interactive Zsh; no key is bound automatically.

```zsh
rodlog-recover-widget() {
  local corrected
  corrected=$(rodlog shell recover-buffer "$BUFFER") || { zle redisplay; return 0; }
  BUFFER=$corrected
  CURSOR=$#BUFFER
  zle redisplay
}
zle -N rodlog-recover-widget
# Choose a free binding, for example:
# bindkey '^Xr' rodlog-recover-widget
```

## Enter recovery (opt-in)

Source `scripts/rodlog-zle.zsh` after existing ZLE configuration and call `rodlog-enable-enter-recovery`. The wrapper preserves the existing accept-line widget. Only literal Git commands are checked against the native inventory in this initial version. Exact matches and uncertain suggestions pass through; selecting a correction edits the buffer without execution. Cancel leaves the buffer unchanged. `rodlog-disable-enter-recovery` restores the previous widget. Native discovery can incur latency on cache misses; other tools are intentionally not intercepted yet.

## Two-token recovery

Smart Enter also recognizes the explicit Git executable typo set `got`, `gti`, `igt` when no executable, alias or function shadows it. A confident subcommand typo is still required. The selected correction replaces both literal tokens, preserving remaining source. This is a bounded first step, not general PATH fuzzy matching.

## Dynamic executable discovery

Missing executable names are matched against executable regular files in PATH, including symlinks to executable files. Existing executable names are never rewritten. The scan is bounded to 16,384 directory entries and abstains if the bound is exceeded. No discovered executable is launched during enumeration. Smart Enter still requires a confident Git subcommand correction; other providers and standalone executable recovery are not yet enabled. The Zsh wrapper bypasses existing aliases, functions, builtins and reserved words. PATH scans are not cached yet.

See [RECOVERY.md](RECOVERY.md) for the implementation history and current limitations.
