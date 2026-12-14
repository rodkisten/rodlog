package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var terminalMetadata = regexp.MustCompile(`^(daemon version|extension connected|status): ([^\r\n]+)$`)

func terminalMetadataLine(line string, opts Options)(string,bool) {
 clean:=strings.TrimRight(line,"\r\n")
 m:=terminalMetadata.FindStringSubmatch(clean)
 if m==nil{return line,false}
 role:=ui.Text
 switch m[1] {
 case "daemon version":
  tokens:=ui.TokenizeText(m[2])
  if len(tokens)!=1 || tokens[0].Role!=ui.Version{return line,false}
  role=ui.Version
 case "extension connected","status":
  switch m[2] {
  case "true","online","connected":role=ui.Success
  case "false","offline","disconnected":role=ui.Warning
  default:return line,false
  }
 }
 t:=prismTerminal(opts.SemanticColors,opts.Color)
 rendered:=t.Render(ui.Line(ui.Result,ui.Text,ui.Span{Text:m[1]+": ",Role:ui.Muted},ui.Span{Text:m[2],Role:role}))
 return strings.TrimRight(rendered,"\r\n")+line[len(clean):],true
}
