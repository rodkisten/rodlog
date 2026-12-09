# Initial color audit

Targeted source inspection; not an exhaustive inventory. Numeric attributes (bold, dim, reset) must be distinguished from colors.

## aggregate_colors.go

- L9: `var originPalette = []string{"36", "35", "34", "96", "95", "94"}`

## docker_theme.go

- L22: `Done:            "32",`
- L24: `Error:           "31",`

## docker_highlight.go

- L17: `{regexp.MustCompile('(?i)\b(?:healthy|health: healthy|started|running|created|pulled|ready|listening)\b'), "32"},`
- L18: `{regexp.MustCompile('(?i)\b(?:unhealthy|health: unhealthy|oomkilled|out of memory|permission denied|connection refused|exited \(\d+\)|fatal)\b'), "31"},`
- L19: `{regexp.MustCompile('(?i)\b(?:restarting|stopping|waiting|retrying|health: starting)\b'), "33"},`
- L25: `color := "36"`
- L30: `color = "32"`
- L32: `color = "31"`
- L37: `return colorDockerSpan(text, loc, "36"), true`

## highlight.go

- L27: `{expression: regexp.MustCompile('^\s*--- PASS:'), color: "32", priority: 20},`
- L28: `{expression: regexp.MustCompile('^\s*--- FAIL:'), color: "31", priority: 20},`
- L29: `{expression: regexp.MustCompile('^\s*--- SKIP:'), color: "33", priority: 20},`
- L42: `color:      "31",`
- L47: `color:      "35",`
- L52: `color:      "31",`
- L57: `color:      "36",`
- L67: `color:      "31",`
- L72: `color:      "33",`
- L82: `color:      "32",`
- L87: `color:      "36",`

## diagnostic_render.go

- L114: `codeBadge = " " + wrapANSI(semanticColor(colors.Info, "36"), "["+d.Code+"]")`
- L246: `wrapANSI(semanticColor(colors.Location, "36"), icons.Location),`
- L396: `wrapANSI(semanticColor(colors.Warning, "33"), icons.Candidate),`
- L402: `wrapANSI(semanticColor(colors.Info, "36"), icons.Signature),`
- L408: `wrapANSI(semanticColor(colors.Location, "36"), icons.Location),`
- L417: `fmt.Fprintf(out, "    %s %s\n", wrapANSI(semanticColor(colors.Info, "36"), icons.Documentation), wrapANSI("2", doc))`
- L484: `fmt.Fprintf(out, "  %s %s", wrapANSI(semanticColor(colors.Info, "36"), icons.Definition), label)`
- L486: `fmt.Fprintf(out, "  %s %s", wrapANSI(semanticColor(colors.Location, "36"), icons.Location), wrapANSI("2", location))`
- L489: `fmt.Fprintf(out, "    %s %s\n", wrapANSI(semanticColor(colors.Info, "36"), icons.Signature), renderSignatureFocusWithDetail(item, colors, theme, detail))`
- L492: `fmt.Fprintf(out, "    %s %s\n", wrapANSI(semanticColor(colors.Info, "36"), icons.Documentation), wrapANSI("2", item.Documentation))`
- L497: `fmt.Fprintf(out, "  %s", wrapANSI(semanticColor(colors.Info, "36"), icons.Related))`
- L499: `fmt.Fprintf(out, " %s %s", wrapANSI(semanticColor(colors.Location, "36"), icons.Location), wrapANSI("2", location))`
- L572: `focus = wrapANSI("1;4;"+semanticColor(colors.Error, "31"), ansiPattern.ReplaceAllString(focus, ""))`
- L585: `wrapANSI(semanticColor(colors.Error, "31"), icons.Explanation),`
- L620: `return iconOrDefault(icons.Warning, "⚠") + " WARNING", semanticColor(colors.Warning, "33")`
- L622: `return iconOrDefault(icons.Success, "✓") + " SUCCESS", semanticColor(colors.Success, "32")`
- L624: `return iconOrDefault(icons.Info, "ℹ") + " INFO", semanticColor(colors.Info, "36")`
- L626: `return iconOrDefault(icons.Error, "✖") + " ERROR", semanticColor(colors.Error, "31")`
- L670: `return message[:spans[2]] + wrapANSI(semanticColor(colors.Error, "31"), message[spans[2]:spans[3]]) + message[spans[3]:spans[4]] + wrapANSI(semanticColor(colors.Success, "32"), message[spans[4]:spans[5]]) + message[spans[5]:]`
- L673: `return wrapANSI(semanticColor(colors.Warning, "33"), match)`
- L690: `return render(a, semanticColor(colors.Success, "32")), render(b, semanticColor(colors.Error, "31"))`

## generic_json.go



## pnpm_render.go

- L71: `info := semanticColor(colors.Info, "36")`
- L72: `success := semanticColor(colors.Success, "32")`
- L73: `warning := semanticColor(colors.Warning, "33")`
- L107: `level = semanticColor(colors.Error, "31")`
- L330: `info := semanticColor(opts.SemanticColors.Info, "36")`
- L331: `code := semanticColor(opts.SemanticColors.Code, "35")`
- L332: `muted := semanticColor(opts.SemanticColors.Muted, "90")`
- L359: `info := semanticColor(opts.SemanticColors.Info, "36")`
- L360: `success := semanticColor(opts.SemanticColors.Success, "32")`
- L361: `warning := semanticColor(opts.SemanticColors.Warning, "33")`
- L417: `valueColor := semanticColor(opts.SemanticColors.Info, "36")`
- L419: `valueColor = semanticColor(opts.SemanticColors.Success, "32")`

## ui/origin.go

- L30: `Go:"38;2;0;173;216",Rust:"38;2;222;165;132",TSC:"38;2;80;151;225",`
- L31: `PNPM:"38;2;249;173;0",NPM:"38;2;240;105;105",Docker:"38;2;36;150;237",`
- L32: `Vitest:"38;2;166;215;40",Python:"38;2;255;211;67",NodeJS:"38;2;104;160;99",`
- L33: `Shell:"38;2;187;154;247",Orb:"38;2;196;167;231",Generic:"37",`
- L43: `if style==""{style="37"}`

## cmd/rodlog/config.go



## preset.go

- L97: `color := "36"`
- L100: `color = "31"`
- L102: `color = "35"`
- L104: `color = "33"`
- L106: `color = "36"`
- L108: `color = "35"`
- L119: `rules = append(rules, highlightRule{expression: regexp.MustCompile('\x27[^\x27\r\n]+\x27'), color: "35", priority: 11})`

