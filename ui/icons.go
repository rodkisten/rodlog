package ui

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

// StatusLine separates semantic icon, main text and secondary metadata.
func StatusLine(kind Kind, role Role, label, metadata string, ascii bool) Node {
 spans := []Span{{Text:Glyph(role,ascii),Role:role},{Text:" "+label,Role:Text}}
 if metadata != "" { spans = append(spans, Span{Text:"\n  "+metadata,Role:Muted}) }
 spans = append(spans,Span{Text:"\n",Role:Text})
 return Line(kind,role,spans...)
}
