package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var packageProgress = regexp.MustCompile(`^Progress: resolved [0-9]+, reused [0-9]+, downloaded [0-9]+, added [0-9]+(, done)?$`)
var npmInstallResult = regexp.MustCompile(`^(added|removed|changed) [0-9]+ packages?\b.*$`)

// renderPrismPackages preserves reported counts and durations.
func renderPrismPackages(text string, tool Tool, opts Options)(string,bool){
 clean:=strings.TrimRight(text,"\r\n")
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 role:=ui.Info
 switch {
 case tool==PNPM && packageProgress.MatchString(clean):
  if strings.HasSuffix(clean,", done"){role=ui.Success}
 case tool==PNPM && strings.HasPrefix(clean,"Done in "):role=ui.Success
 case tool==NPM && npmInstallResult.MatchString(clean):role=ui.Success
 default:return text,false
 }
 return terminal.Render(ui.ProgressLine("",clean,role))+text[len(clean):],true
}
