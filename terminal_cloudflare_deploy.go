package rodlog

import (
 "regexp"
 "strings"

 "github.com/rodkisten/rodlog/ui"
)

var terminalCFUpload = regexp.MustCompile(`^Total Upload: ([0-9.]+ [KMGT]?i?B) / gzip: ([0-9.]+ [KMGT]?i?B)$`)
var terminalCFDeploy = regexp.MustCompile(`^(Uploaded|Deployed) (.+) \(([0-9.]+) sec\)$`)

func terminalCloudflareDeploy(line string, opts Options) (string, bool) {
 clean := strings.TrimRight(line, "\r\n")
 end := line[len(clean):]
 if !opts.Color || end == "" { return line, false }
 t := prismTerminal(opts.SemanticColors, opts.Color)
 if m := terminalCFUpload.FindStringSubmatch(clean); m != nil {
  sep := " · "
  if opts.ViewportWidth > 0 && opts.ViewportWidth < 60 { sep = end + "  " }
  return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text:"  "+ui.MetadataGlyph(ui.IconSize,opts.ASCIISymbols)+" Bundle ",Role:ui.Muted},ui.Span{Text:m[1],Role:ui.Size},ui.Span{Text:sep+"Gzip ",Role:ui.Muted},ui.Span{Text:m[2],Role:ui.Size}))+end,true
 }
 if m := terminalCFDeploy.FindStringSubmatch(clean); m != nil {
  return t.Render(ui.Line(ui.Result,ui.Text,ui.Span{Text:"✓ "+m[1]+" ",Role:ui.Success},ui.Span{Text:m[2],Role:ui.Primary},ui.Span{Text:" · "+ui.MetadataGlyph(ui.IconDuration,opts.ASCIISymbols)+" "+m[3]+"s",Role:ui.Duration}))+end,true
 }
 return line,false
}
