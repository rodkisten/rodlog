package ui

// DefaultOriginPalette returns an independent, customizable SGR palette.
func DefaultOriginPalette() OriginPalette {
 return OriginPalette{
 Go:"38;2;0;173;216",Rust:"38;2;222;165;132",TSC:"38;2;80;151;225",
 PNPM:"38;2;249;173;0",NPM:"38;2;240;105;105",Docker:"38;2;36;150;237",
 Vitest:"38;2;166;215;40",Python:"38;2;255;211;67",NodeJS:"38;2;104;160;99",
 Shell:"38;2;187;154;247",Orb:"38;2;196;167;231",Generic:"37",
 Origin("PLAYWRIGHT"):"38;2;69;190;139", Origin("JSON"):"38;2;125;207;255", Origin("STEP"):"38;2;187;154;247", Origin("OXFMT"):"38;2;125;207;255", Origin("OXLINT"):"38;2;125;207;255",
 Origin("GIT"):"38;2;240;105;105", Origin("CF"):"38;2;224;175;104", Origin("RUSTRAK"):"38;2;187;154;247", Origin("HEALTH"):"38;2;158;206;106", Origin("PRISMA"):"38;2;80;151;225",
 }
}

