# Semantic theme engine

Renderers must consume semantic roles, not literal foreground colors. Named palette values resolve to semantic roles and origin roles at configuration load time. ANSI encoding and text attributes belong to the terminal layer.

## Implementation checklist

- [ ] Audit literal SGR, RGB, hex and terminal color constructors across production renderers.
- [ ] Add named palette resolution with unknown-reference and cycle validation.
- [ ] Integrate TOML configuration while preserving existing literal color overrides.
- [ ] Migrate all renderers, including diagnostics, syntax highlighting, Docker, test adapters, progress, JSON and summaries.
- [ ] Centralize default themes and fallback colors.
- [ ] Add architectural regression checks and NO_COLOR coverage.
- [ ] Run CI, VPS validation and kitchen sink before merge.

Default theme definitions and ANSI encoding primitives are the only permitted locations for concrete color values. Test fixtures may contain explicit expected colors.
