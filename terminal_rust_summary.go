package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var cargoSummaryPattern = regexp.MustCompile(`^\s*test result: (ok|FAILED)\. [0-9]+ passed; [0-9]+ failed(?:; [0-9]+ (?:ignored|measured|filtered out))*(?:; finished in [0-9]+(?:\.[0-9]+)?s)?$`)
var cargoSummaryCounter = regexp.MustCompile(`\b([0-9]+) (passed|failed|ignored|measured|filtered out)\b`)

func cargoSummarySpans(clean string) []ui.Span {
 var spans []ui.Span
 pos:=0
 for _,m:=range cargoSummaryCounter.FindAllStringSubmatchIndex(clean,-1) {
  spans=append(spans,ui.TokenizeText(clean[pos:m[0]])...)
  role:=ui.Number
  switch clean[m[4]:m[5]] {
  case "passed": role=ui.Success
  case "failed": role=ui.Error
  case "ignored": role=ui.Warning
  }
  if strings.Trim(clean[m[2]:m[3]],"0")=="" {role=ui.Muted}
  spans=append(spans,ui.Span{Text:clean[m[0]:m[1]],Role:role})
  pos=m[1]
 }
 return append(spans,ui.TokenizeText(clean[pos:])...)
}

func terminalRustSummary(line string,opts Options)(string,bool) {
 clean:=strings.TrimRight(line,"\r\n")
 m:=cargoSummaryPattern.FindStringSubmatch(clean)
 if m==nil {return line,false}
 if !opts.Color {return line,true}
 t:=prismTerminal(opts.SemanticColors,opts.Color)
 role,label:=ui.Success,"PASS"
 if m[1]=="FAILED" {role,label=ui.Error,"FAIL"}
 return t.ResponsiveProcessBadge(ui.Rust,label,role,prismOriginPalette(opts),opts.ViewportWidth)+" "+t.Render(ui.Line(ui.Result,ui.Text,cargoSummarySpans(clean)...))+line[len(clean):],true
}
