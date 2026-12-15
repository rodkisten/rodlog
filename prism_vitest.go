package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var vitestFileResult = regexp.MustCompile(`^\s*([✓❯×])\s+(\S+\.[cm]?[jt]sx?)\s+\(([^)]*tests?[^)]*)\)(.*)$`)
var vitestCaseResult = regexp.MustCompile(`^\s*([✓×])\s+(.+)$`)

// renderPrismVitestResult treats runner status lines as outcomes, not
// independent compiler diagnostics. Assertion headers remain diagnostic events.
func renderPrismVitestResult(text string, opts Options) (string,bool) {
 clean:=strings.TrimRight(text,"\r\n")
 ending:=text[len(clean):]
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 if m:=vitestFileResult.FindStringSubmatch(clean); m!=nil {
  role:=ui.Success
  if m[1]!="✓" { role=ui.Error }
  label:="PASS"
  if role==ui.Error {label="FAIL"}
  head:=terminal.ResponsiveProcessBadge(ui.Vitest,label,role,prismOriginPalette(opts),opts.ViewportWidth)+" "+terminal.Render(ui.Inline(" ",ui.ResultLine(role,ui.Glyph(role,opts.ASCIISymbols)),ui.Line(ui.Result,ui.Text,ui.Span{Text:m[2],Role:ui.File})))
  meta:=terminal.Render(ui.Line(ui.Result,ui.Muted,vitestMetadata("("+m[3]+")"+m[4])...))
  return terminalMetadataPair(head,meta,opts.ViewportWidth,ending)+ending,true
 }
 if m:=vitestCaseResult.FindStringSubmatch(clean); m!=nil {
  role:=ui.Success
  if m[1]=="×" { role=ui.Error }
  return "  "+terminal.Render(ui.Line(ui.Result,ui.Text,append([]ui.Span{{Text:ui.Glyph(role,opts.ASCIISymbols)+" ",Role:role}},vitestMetadata(m[2])...)...))+ending,true
 }
 return text,false
}
