package ui

import (
 "strings"
 "github.com/charmbracelet/x/ansi"
)

// Origin identifies the producer independently of event severity.
type Origin string
type OriginPalette map[Origin]string

const (
 Go Origin = "GO"
 Rust Origin = "RUST"
 TSC Origin = "TSC"
 PNPM Origin = "PNPM"
 NPM Origin = "NPM"
 Docker Origin = "DOCKER"
 Vitest Origin = "VITEST"
 Python Origin = "PYTHON"
 NodeJS Origin = "NODE"
 Shell Origin = "SHELL"
 Orb Origin = "ORB"
 Generic Origin = "LOG"
)

// DefaultOriginPalette returns an independent, customizable SGR palette.
func DefaultOriginPalette() OriginPalette {
 return OriginPalette{
 Go:"38;2;0;173;216",Rust:"38;2;222;165;132",TSC:"38;2;80;151;225",
 PNPM:"38;2;249;173;0",NPM:"38;2;240;105;105",Docker:"38;2;36;150;237",
 Vitest:"38;2;166;215;40",Python:"38;2;255;211;67",NodeJS:"38;2;104;160;99",
 Shell:"38;2;187;154;247",Orb:"38;2;196;167;231",Generic:"37",
 }
}

// OriginBadge renders a fixed-width origin label using the supplied palette.
func (t Terminal) OriginBadge(origin Origin, palette OriginPalette) string {
 if origin=="" {origin=Generic}
 label:=string(origin)
 if !t.Color{return label}
 style:=palette[origin]
 if style==""{style="37"}
 originTerminal:=Terminal{Color:true,Palette:Palette{Accent:style}}
 return originTerminal.Badge(label+strings.Repeat(" ",max(0,6-ansi.StringWidth(label))),Accent,1)
}

// ProcessBadge combines independent origin and severity segments.
func (t Terminal) ProcessBadge(origin Origin,label string,role Role,palette OriginPalette) string {
 if !t.Color{return "["+t.OriginBadge(origin,palette)+" | "+label+"]"}
 return t.OriginBadge(origin,palette)+t.StatusBadge(label,role)
}
