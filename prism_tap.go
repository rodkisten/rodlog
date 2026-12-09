package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var tapResult = regexp.MustCompile(`^([ \t]*)(ok|not ok) ([0-9]+)(.*)$`)

// renderPrismTAP preserves test numbers, names and TAP directives.
func renderPrismTAP(text string, opts Options) (string,bool) {
 clean:=strings.TrimRight(text,"\r\n")
 m:=tapResult.FindStringSubmatch(clean)
 if m==nil { return text,false }
 role:=ui.Success
 if m[2]=="not ok" { role=ui.Error }
 if strings.Contains(strings.ToUpper(m[4]),"# SKIP") || strings.Contains(strings.ToUpper(m[4]),"# TODO") { role=ui.Warning }
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 return m[1]+terminal.OriginBadge(ui.NodeJS,ui.DefaultOriginPalette())+" "+terminal.Render(ui.Inline(" ",ui.ResultLine(role,ui.Glyph(role,opts.ASCIISymbols)+" "+m[2]),ui.Line(ui.Result,ui.Text,ui.Span{Text:m[3]+m[4]})))+text[len(clean):],true
}
