# Semantic theme engine

Rodlog resolves named palette aliases before rendering. Semantic roles describe intent; terminal styles encode presentation.

## Configuration

```toml
[palette]
red = "#F7768E"
green = "#9ECE6A"
yellow = "#E0AF68"
blue = "#7AA2F7"
purple = "#BB9AF7"
cyan = "#7DCFFF"
muted = "#565F89"
text = "#C0CAF5"

[semantic]
error = "red"
warning = "yellow"
success = "green"
info = "blue"
muted = "muted"
code = "purple"
location = "cyan"
divider = "muted"
border = "muted"
link = "blue"
subtle = "text"

[semantic.origins]
GO = "cyan"
DOCKER = "blue"
"@orb/api" = "purple"

[syntax]
style = "monokai"
profile = "truecolor"

[syntax.tokens]
keyword = "purple"
string = "green"
comment = "muted"
function = "blue"
number = "yellow"
type = "cyan"
```

Use `rodlog --config path/to/config.toml`. Palette entries may reference other entries; cycles and invalid colors are rejected. Existing literal color overrides remain supported. Syntax token overrides require RGB colors and are layered over a Chroma style. Supported token roles: keyword, string, number, comment, function, type, operator, punctuation, name, constant.

Workspace progress uses an exact origin override, then an uppercase override, then a deterministic default. Explicit origin options take precedence for process badges. Explicit Docker divider overrides take precedence over the semantic divider.

## Architecture

Renderers should consume semantic roles and named text attributes. Default colors belong in theme definitions, not rendering logic. The syntax style cache is synchronized and bounded to 64 entries.

## Validation

Run `go test -race ./...`, `go vet ./...` and `bash fixtures/prism-chroma.sh` with the current binary installed.

The AST regression test currently protects a selected set of migrated renderers, not the entire repository. Legacy severity and other unmigrated paths remain compatibility work. VPS validation must be performed against the exact feature branch before merge.
