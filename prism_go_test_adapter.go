package rodlog

import (
 "regexp"
 "strings"

 "github.com/rodkisten/rodlog/ui"
)

var goTestRun = regexp.MustCompile(`^([ \t]*)=== (RUN|PAUSE|CONT)\s+(\S+)\s*$`)
var goTestResult = regexp.MustCompile(`^([ \t]*)--- (PASS|FAIL|SKIP):\s+(\S+)\s+\(([^)]+)\)\s*$`)

// renderPrismGoTest keeps test names explicit, including parallel subtests.
func renderPrismGoTest(text string, opts Options) (string,bool) {
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 ending:=text[len(strings.TrimRight(text,"\r\n")):]
 if m:=goTestRun.FindStringSubmatch(strings.TrimRight(text,"\r\n")); m!=nil {
  return m[1]+terminal.Render(ui.StepLine(m[2]+" "+m[3]))+ending,true
 }
 if m:=goTestResult.FindStringSubmatch(strings.TrimRight(text,"\r\n")); m!=nil {
  role:=ui.Success
  if m[2]=="FAIL" { role=ui.Error }
  if m[2]=="SKIP" { role=ui.Warning }
  node:=ui.Inline(" ",ui.ResultLine(role,ui.Glyph(role,opts.ASCIISymbols)+" "+m[2]),ui.Line(ui.Result,ui.Text,ui.Span{Text:m[3]}),ui.Line(ui.Result,ui.Muted,ui.Span{Text:"("+m[4]+")"}))
  return m[1]+terminal.Render(node)+ending,true
 }
 return text,false
}
