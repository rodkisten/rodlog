# Rodlog recovery architecture

## Evolution

| Stage | Commit | Outcome |
|---|---|---|
| Hybrid matcher | cf097eb | Weighted Damerau-Levenshtein, prefix, context, keyboard and optional frequency |
| Discovery | da53cf7 | Merge curated and completion catalogs |
| Allocation optimization | aa7ffd1 | Contiguous matrix and score once |
| Conservative suggestions | da724c8 | Exact-match and ambiguity guards |
| Git isolation | 93a3ebb | Avoid completion field contamination |
| Native Git | 366553d | Native inventory |
| Provider transport | a7fc5f1 | Bounded process and output |
| More providers | 9eaf28f | Go, Cargo, Docker, pnpm |
| Cache | 33f7aca | Scoped 30-second inventory cache |
| Typed candidates | 7551ace | Additive JSON v1 kind |
| Alias and cleanup | b6b186f | Git aliases and stale cache pruning |
| Rodtui | 6b33161 | Validated index and value selection |
| Buffer recovery | b3f670c | AST source span replacement |
| Smart Enter | fc457f5 | Opt-in ZLE wrapper |
| Double recovery | 11e868d | Executable and subcommand correction |

## Runtime

ZLE accept-line -> recover-check -> recover-buffer -> Rodtui choose -> validated selection -> edited buffer. A subsequent Enter executes through the original widget. No selected command is executed by Rodlog.

The JSON v1 contract remains additive. The matcher uses heuristic weights, not calibrated probabilities. See MATCHING.md for thresholds, provider bounds and cache policy.

## Evidence

User-reported local Go tests passed across six packages after double recovery. Interactive Rodtui output confirmed index/value selection and the corrected buffer git stash for got stsh. The Smart Enter Git correction was observed in screenshots. These are manual observations, not automated end-to-end coverage.

## Current limits

Only simple literal commands with at least two tokens are supported by buffer recovery. Smart Enter currently requires Git and a confident subcommand typo. Dynamic PATH discovery replaces hardcoded executable typo names, but does not yet enable standalone command recovery or nested commands. Aliases/functions are protected by the Zsh wrapper, not visible to the Go process. PATH scan caching, typed flags, Orb notification coordination and terminal cleanup remain open.

## Validation

Run go test ./... -count=1. Source scripts/rodlog-zle.zsh after existing widgets and call rodlog-enable-enter-recovery. Test valid git status, typo git chekotu develop, and double typo got stsh. Cancel must preserve the original buffer. Disable using rodlog-disable-enter-recovery.

## Standalone executable recovery

A single literal missing executable can now be corrected through the same validated Rodtui selection. Existing commands and complex syntax are rejected. The ZLE wrapper invalidates its display before opening the external UI; terminal cleanup still needs interactive verification. Multi-token Smart Enter remains Git-specific.

## ZLE wrapper recursion

Autosuggestions may wrap accept-line after installation. Do not recapture that chain on repeated sourcing. A dynamically scoped reentrancy guard falls back to native .accept-line on recursive entry. Restart the shell to discard chains captured by older versions. This fallback bypasses custom wrappers only during recursion.

## Compact selector

Single-candidate recovery omits --filter; multiple candidates retain search. Both use the same validated JSON selection contract. This does not yet guarantee terminal cleanup. Manual observations confirmed gti and pnmp suggestions, while pnmo abstained; the latter remains a calibration case rather than a reason to relax all short-word thresholds.

## Short keyboard slips

Short words of four to six characters may admit two edits only when an adjacent transposition followed by one neighboring QWERTY key substitution explains the typo. Existing score and ambiguity margins remain unchanged. Example: pnmo -> pnpm in an isolated catalog; competing PATH names can still cause abstention. This is a heuristic, not a learned model.

## Explain executable recovery

Run `rodlog shell recover-explain pnpo` for JSON containing the inventory size, selected candidate, overall decision and up to 20 ranked candidates with scores, edit distances and eligibility reasons. Eligible candidates are shown first. Length-filtered names are omitted. No candidate is executed. The overall no_confident_match reason covers both ambiguity and lack of eligible candidates. This diagnostic does not inspect ZLE aliases or functions.

## Ambiguous and joined executable recovery

Standalone missing executables now present up to six eligible candidates within the existing score margin. Exact matches still suppress recovery. If no executable candidate is eligible, a joined Git command may be split using a three-letter prefix within one edit of git and the native Git inventory. A unique two-edit suffix of at least five characters is allowed after this contextual prefix. Examples: gitcommit, gitcomkt, gotcommit. This first implementation is Git-specific and accepts standalone tokens only. Multi-token contextual ambiguity remains pending.

## Registered-provider joined recovery

Joined standalone tokens now consider Git, pnpm, Docker, Cargo and Go using their existing discovery and documented catalogs. Only installed registered tools are queried; prefix distance is limited to one edit and suffix matching uses exact or conservative fuzzy matches. Existing executable candidates retain priority. Nested subcommands and trailing arguments remain unsupported by this path.

## Joined tokens with arguments and nested paths

For a simple command with a missing first executable token, joined recovery may replace only that token and preserve all trailing source bytes, including quoting and flags. Existing executables, assignments, redirections, background and compound commands remain excluded. A bounded seed catalog recognizes exact concatenated nested Git and Docker paths, including remote rename and compose up. This catalog is not yet dynamically discovered; fuzzy nested paths remain pending.

## Permanent kitchen sink

`rodlog shell kitchen-sink [--json] [--failed]` runs 63 preflight cases without executing the source commands or opening a selector. Exit 1 means divergence; exit 2 means invalid options. Timings are in-process and not comparable directly to the original shell loop (which included process startup). Results depend on installed tools and PATH. Baseline from the VPS: 61/63, 20.71 ms mean, 1304.91 ms total. The nested typo case is now classified as partial recovery, not proof of a complete correction. gitcomkt remains an expected recovery regression target.

## Exact suggestion verification

`rodlog shell recover-preview SOURCE` returns JSON containing the same corrected buffers offered by the interactive selector, without launching it. The kitchen sink now checks that the expected full correction occurs among the offered choices for every positive case. Partial nested recovery is deliberately a failing regression target until the complete correction is offered. Timing includes preview work and is not comparable with preflight-only measurements. No suggested command is executed.

## Combined candidates and nested typo recovery

Joined candidates precede standalone executable alternatives instead of being suppressed by them. The bounded nested catalog also supports two simultaneous one-edit typos in literal command paths, preserving whitespace and arguments. Ambiguous paths abstain. Valid parent commands are not reinterpreted by this new rule. The gitcomkt regression remains open.

## Bounded joined Git ambiguity

When the conservative single-choice matcher abstains, joined Git recovery may offer up to six two-edit suffix candidates sharing the first two suffix bytes, for suffixes at least five bytes long. The interactive selector still requires confirmation. Global matcher thresholds are unchanged. This contextual fallback is intended to address the gitcomkt regression without a literal typo exception.

## Turbo phase 1

Confirmed VPS baseline: 63/63, 802.14 ms total, 12.73 ms mean. Preview no longer calls the full preflight before repeating executable and nested discovery; the native Git eligibility gate remains in place. Kitchen sink still independently verifies preflight and preview, and now reports nearest-rank p50/p95/p99 over all cases, including when --failed is used. JSON adds p50_ms, p95_ms and p99_ms. Persistent PATH caching is not yet implemented.

## Turbo phase 2: PATH inventory cache

Baseline after phase 1: 63/63, 654.06 ms total, 10.38 ms mean, p50 7.84 ms, p95 26.21 ms, p99 65.61 ms. PATH inventory is cached in memory and in the private user cache directory (rodlog/path/inventory.json). A fingerprint includes PATH, absolute directories and directory metadata. TTL is 15 seconds; permission-only changes and symlink target changes may remain stale until expiry. LookPath still validates selected executables. Writes use a private temporary file and atomic rename; invalid or oversized cache records are ignored. Set RODLOG_PATH_CACHE=0 to bypass both caches. One disk record bounds storage; alternating PATH configurations may cause misses. Cache hit/miss metrics are not yet exposed.

## Warp phase 1

VPS baseline: 63/63 in all modes; PATH disabled 9.67 ms mean, cold 4.33 ms, warm 2.67 ms. Native provider inventories now have a bounded process-local cache (64 entries, original disk creation timestamp, existing 30-second TTL and bypass rules). Kitchen sink reports L1/L2 hits, misses and cumulative nanoseconds for PATH and provider discovery. Metrics are aggregate, not per-provider, and include lookup overhead. JSON adds metrics. No AST optimization yet.

## Terminal dashboard

Kitchen sink now renders a compact Unicode summary by default, including when piped to copy. Use --plain for the previous text summary or --json for unchanged machine-readable output. ANSI status color is restricted to terminal output. Confirmed Warp baseline: 63/63, warm mean 2.33 ms, p99 5.84 ms.

## Rodtui dashboard adapter

Use `rodlog shell kitchen-sink --tui` in a terminal to render the summary and latency-ranked scenarios through the documented Rodtui layout text/list widgets. `--failed` filters the scenario list; `--json` and `--plain` retain their existing behavior. Missing Rodtui, non-terminal output or renderer errors fall back to the existing dashboard. The adapter passes structured JSON as argv without shell evaluation. Rich chart widgets and interactive detail inspection are pending runtime verification.

## Native Rodtui widgets

The dashboard now consumes existing Rodtui rounded panels, semantic status, styled text, progress and table widgets. Summary and cache metrics are static rather than selectable lists. The scenario table is ranked by latency. Requires a Rodtui build supporting the documented LAYOUT-WIDGETS and LAYOUT-STYLE contracts; older builds fall back to text. Detail inspector remains pending.

## Scenario inspector

Enter on a scenario row opens a native Rodtui modal with the recorded group, input, expected recovery, actual candidates, elapsed time and check codes. Esc closes it. No commands are executed. Requires Rodtui row details support; older builds use the textual fallback.

### Semantic dashboard palette

Scenario cells use semantic pass/fail colors, latency thresholds (10 ms amber, 30 ms red), muted headers and a background-only selection. These thresholds are presentation hints, not test failure criteria. Requires Rodtui semantic table styling.

The compact dashboard uses borderless sections and ten-segment cache indicators; cache counters and timing remain visible. Detail dialogs scroll with the updated Rodtui.

## Single-process ZLE recovery

The Enter widget calls `recover-buffer` directly. Exit 3 delegates to the previous accept-line widget; exit 0 updates the buffer without executing it; cancellation or other errors preserve the buffer. The standalone recover-check command remains available for diagnostics. Eligible commands invalidate and redraw the prompt even when no candidates exist.

## Contextual multi-typo recovery

For an unrecognized executable followed by a literal subcommand, known installed tools can supply contextual evidence for a one-edit executable correction plus a confident subcommand match. Exact existing executables take precedence. Git pre-execution suggestions now use the same conservative native-inventory candidate that passed the eligibility gate, instead of presenting unrelated lower-ranked commands.

Joined recovery also permits a narrowly bounded two-edit tool prefix when its initial letter is preserved and a longer suffix has a unique nearest match within two edits and preserves its first two letters. The normal matcher thresholds are unchanged. Arguments and spacing are preserved; corrections require explicit selection and do not execute the command.

The kitchen sink now measures the single candidate-planning path used by the Enter widget, not a second independent preflight. As a result its timings are not directly comparable with earlier versions that performed both operations. Dedicated tests verify that recover-check agrees with the candidate planner.

### Vitest integration

CI builds Rodlog first, installs pinned Vitest and pnpm in an isolated temporary directory, then runs the recovery integration suite against the freshly built binary via `RODLOG_BIN`. The suite checks correction, idempotence, safety and every Kitchen Sink JSON result without executing suggested commands.

### Overview export

`rodlog shell kitchen-sink --overview` emits one versioned JSON overview payload for external renderers. It includes summary, latency in milliseconds, cache metrics (time counters in nanoseconds) and scenario results. Overview takes precedence over other output formats; `--failed` filters results only. Exit 1 still indicates failed scenarios. This is a renderer-independent contract, not a Garden UI registration.

### Global command overview

Use `rodlog exec --overview -- COMMAND ARGS` or `rodlog --overview -- COMMAND ARGS`. Existing parsers feed a final JSON overview with command-result, metric-grid, log-viewer, diagnostics and semantic build-steps. Stdin-only `rodlog --overview` reports unknown command status because upstream exit status is unavailable. Logs are merged, bounded to 256 events, and may contain sensitive output; review before sharing. Specialized dependency, audit, test and cache summaries remain TODO.

Specialized overview components are emitted only when recognizable evidence exists: Node test counters, Rust test result lines, Vitest passed/failed summaries, npm dependency changes and audit summaries, Docker BuildKit terminal step statuses, stack frames and semantic durations. Unsupported output formats do not imply zero counts. Docker cache counts describe observed terminal steps, not all build operations.

Both overview producers share the same version 1 envelope and components array. Recovery retains its original top-level fields for compatibility. Overview event keys are normalized to lower camel case; the standalone JSONL renderer is unchanged. Nested diagnostic payloads retain their existing schema.
