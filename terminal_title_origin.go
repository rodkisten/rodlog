package rodlog

import (
 "strings"
 "strconv"

 "github.com/rodkisten/rodlog/ui"
)

func terminalTitleOrigin(label string) ui.Origin {
 upper := strings.ToUpper(label)
 words := strings.FieldsFunc(upper, func(r rune) bool { return !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') })
 for _, word := range words {
  switch word {
  case "PNPM": return ui.PNPM
  case "NPM": return ui.NPM
  case "RUST", "CARGO": return ui.Rust
  case "GO": return ui.Go
  case "TSC", "TYPESCRIPT": return ui.TSC
  case "VITEST": return ui.Vitest
  case "DOCKER": return ui.Docker
  case "GIT", "GITHUB": return ui.Origin("GIT")
  case "CF", "CLOUDFLARE", "WRANGLER": return ui.Origin("CF")
  case "OXFMT", "OXLINT", "PRISMA", "RUSTRAK", "HEALTH", "PLAYWRIGHT", "JSON": return ui.Origin(word)
  case "PYTHON": return ui.Python
  case "ORB": return ui.Orb
  case "SCTL", "SCRIPTCAT": return ui.Origin("SCTL")
  }
 }
 switch {
 case strings.Contains(upper,"DEPENDENCIES"): return ui.PNPM
 case strings.Contains(upper,"FORMAT"): return ui.Origin("OXFMT")
 case strings.Contains(upper,"TYPECHECK"): return ui.TSC
 case strings.Contains(upper,"TEST"): return ui.Vitest
 }
 return ui.Origin("STEP")
}

// Only generic titles inherit the preceding Rust section.
func terminalContextOrigin(label string, context ui.Origin) ui.Origin {
	switch strings.ToUpper(strings.TrimSpace(label)) {
	case "TYPECHECK", "TESTS", "FORMAT", "BUILD", "INSTALL":
		if context == ui.Rust {
			return context
		}
	}
	return terminalTitleOrigin(label)
}

// Powerline backgrounds require RGB. Unsupported custom SGR styles use defaults.
func terminalOriginRGB(origin ui.Origin, palette ui.OriginPalette) string {
 for _, style := range []string{palette[origin], ui.DefaultOriginPalette()[origin]} {
  parts := strings.Split(style,";")
  for i:=0; i+4<len(parts); i++ {
   if parts[i]!="38" || parts[i+1]!="2" { continue }
   valid:=true
   for _, part:=range parts[i+2:i+5] { n,err:=strconv.Atoi(part); if err!=nil || n<0 || n>255 { valid=false } }
   if valid { return strings.Join(parts[i+2:i+5],";") }
  }
 }
 return "187;154;247"
}
