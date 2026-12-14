package ui

import (
 "strings"
 "github.com/charmbracelet/x/ansi"
)

// Glyph returns the shared status symbol for a semantic role.
func Glyph(role Role, ascii bool) string {
 switch role {
 case Success: if ascii { return "[ok]" }; return "✓"
 case Error: if ascii { return "[!]" }; return "✕"
 case Warning: if ascii { return "[!]" }; return "⚠"
 case Info: if ascii { return ">" }; return "◆"
 default: if ascii { return "-" }; return "◇"
 }
}

// MetadataIcon identifies an entity or measurement independently of status.
type MetadataIcon string

const (
 IconFile MetadataIcon = "file"
 IconDirectory MetadataIcon = "directory"
 IconBranch MetadataIcon = "branch"
 IconCommit MetadataIcon = "commit"
 IconPackage MetadataIcon = "package"
 IconDuration MetadataIcon = "duration"
 IconNetwork MetadataIcon = "network"
 IconCache MetadataIcon = "cache"
 IconDownload MetadataIcon = "download"
 IconUpload MetadataIcon = "upload"
 IconProcess MetadataIcon = "process"
 IconSize MetadataIcon = "size"
)

// MetadataGlyph uses portable Unicode symbols and explicit ASCII fallbacks.
func MetadataGlyph(icon MetadataIcon, ascii bool) string {
 glyphs := map[MetadataIcon][2]string{
  IconFile: {"▤", "[file]"}, IconDirectory: {"▰", "[dir]"},
  IconBranch: {"⑂", "[branch]"}, IconCommit: {"●", "[commit]"},
  IconPackage: {"◇", "[pkg]"}, IconDuration: {"◷", "[time]"},
  IconNetwork: {"↔", "[net]"}, IconCache: {"▣", "[cache]"},
  IconDownload: {"↓", "[down]"}, IconUpload: {"↑", "[up]"},
  IconProcess: {"▶", "[run]"}, IconSize: {"▥", "[size]"},
 }
 pair, ok := glyphs[icon]
 if !ok { return "" }
 if ascii { return pair[1] }
 return pair[0]
}

// StatusLine separates semantic icon, main text and secondary metadata.
func StatusLine(kind Kind, role Role, label, metadata string, ascii bool) Node {
 glyph := Glyph(role,ascii)
 spans := []Span{{Text:glyph,Role:role},{Text:" "+label,Role:Text}}
 if metadata != "" { spans = append(spans, Span{Text:"\n"+strings.Repeat(" ",ansi.StringWidth(glyph)+1)+metadata,Role:Muted}) }
 spans = append(spans,Span{Text:"\n",Role:Text})
 return Line(kind,role,spans...)
}
