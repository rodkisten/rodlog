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

// OriginBadge renders a fixed-width origin label using the supplied palette.
func (t Terminal) OriginBadge(origin Origin, palette OriginPalette) string {
 if origin=="" {origin=Generic}
 label:=string(origin)
 if !t.Color{return label}
 style:=palette[origin]
 if style==""{style=palette[Generic]}
 if style==""{style=DefaultOriginPalette()[Generic]}
 originTerminal:=Terminal{Color:true,Palette:Palette{Accent:style}}
 return originTerminal.Badge(label+strings.Repeat(" ",max(0,6-ansi.StringWidth(label))),Accent,1)
}

// ProcessBadge combines independent origin and severity segments.
func (t Terminal) ProcessBadge(origin Origin,label string,role Role,palette OriginPalette) string {
 if !t.Color{return "["+t.OriginBadge(origin,palette)+" | "+label+"]"}
 return t.OriginBadge(origin,palette)+t.StatusBadge(label,role)
}
