package rodlog

import (
 "strings"

 "github.com/rodkisten/rodlog/ui"
)

// renderPrismBuild preserves the original event text, including durations.
func renderPrismBuild(text string, opts Options) (string, bool) {
 event := ParseBuildEvent(text)
 if event == nil || event.Namespace != "" { return text,false }
 terminal := prismTerminal(opts.SemanticColors,opts.Color)
 switch event.Kind {
 case "build.step","build.pass","build.done","build.success","build.fail","build.failed":

  role := ui.Success
  if event.Kind == "build.step" { role = ui.Info }
  if event.Level == Error { role = ui.Error }
  label, rest, ok := strings.Cut(text," ")
  if !ok { return text,false }
  return terminal.Badge(label+strings.Repeat(" ",7-len(label)),role,1)+" "+rest,true
 default:
  return text,false
 }
}
