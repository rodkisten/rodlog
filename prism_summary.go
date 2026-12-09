package rodlog

import (
 "strings"

 "github.com/rodkisten/rodlog/ui"
)

func prismDiagnosticSummary(opts Options, errors, warnings, groups int) string {
 icons := resolveDiagnosticIcons(opts.DiagnosticIcons,!opts.ASCIISymbols)
 divider := "┄"
 if opts.ASCIISymbols { divider = "-" }
 width := 28
 if opts.ViewportWidth > 0 { width = min(width,max(1,AvailableColumns(opts.ViewportWidth,2))) }
 terminal := prismTerminal(opts.SemanticColors,opts.Color)
 terminal.Palette[ui.Primary] += ";1"
 separator := "  "
 if opts.ViewportWidth > 0 && opts.ViewportWidth < 60 { separator = "\n  " }
 errorRole,warningRole:=ui.Error,ui.Warning
 if errors==0{errorRole=ui.Muted};if warnings==0{warningRole=ui.Muted}
 node := ui.SummaryBlock(
  ui.Line(ui.Summary,ui.Muted,ui.Span{Text:"\n"+strings.Repeat(divider,width)+"\n"}),
  ui.Line(ui.Summary,ui.Text,ui.Span{Text:"  "+icons.Summary+" Diagnostics",Role:ui.Primary},ui.Span{Text:separator+diagnosticCount(errors+warnings,"diagnostic")+" · "+diagnosticCount(groups,"affected group")+"\n",Role:ui.Text}),
  ui.Line(ui.Summary,ui.Text,ui.Span{Text:"  "+icons.Error+" "+diagnosticCount(errors,"error"),Role:errorRole},ui.Span{Text:"   ",Role:ui.Text},ui.Span{Text:icons.Warning+" "+diagnosticCount(warnings,"warning"),Role:warningRole},ui.Span{Text:"\n",Role:ui.Text}),
 )
 return wrapViewport(terminal.Render(node),opts.ViewportWidth)
}
