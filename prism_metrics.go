package rodlog

import (
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

// explicitLogLevel counts only explicit severity labels, not inferred failures.
func explicitLogLevel(text string) (Level,bool) {
 match := severityPrefix.FindStringSubmatch(ansi.Strip(text))
 if len(match)!=2 { return Info,false }
 switch match[1] {
 case "ERROR","FATAL": return Error,true
 case "WARN","WARNING": return Warning,true
 case "SUCCESS": return Success,true
 case "INFO","NOTICE": return Info,true
 default: return Info,false
 }
}

func prismLogSummary(opts Options, counts map[Level]int) string {
 terminal := prismTerminal(opts.SemanticColors,opts.Color)
 node := ui.SummaryBlock(
  ui.Line(ui.Summary,ui.Primary,ui.Span{Text:"  Logs (explicit levels)\n"}),
  ui.Line(ui.Summary,ui.Text,ui.Span{Text:"  "+diagnosticCount(counts[Error],"error"),Role:ui.Error},ui.Span{Text:" · ",Role:ui.Text},ui.Span{Text:diagnosticCount(counts[Warning],"warning"),Role:ui.Warning},ui.Span{Text:"\n",Role:ui.Text}),
 )
 return wrapViewport(terminal.Render(node),opts.ViewportWidth)
}
