package rodlog

import (
 "regexp"
 "strconv"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var vitestTotals = regexp.MustCompile(`^\s*Tests\s+(.+)$`)
var vitestCount = regexp.MustCompile(`([0-9]+) (passed|failed|skipped)`)
var tapCount = regexp.MustCompile(`^# (pass|fail|skipped) ([0-9]+)\s*$`)

type prismTestSummary struct {
 goPackages map[string]int
 vitest map[string]int
 tap map[string]int
 tapActive bool
}

func (s *prismTestSummary) observe(text string, tool Tool) {
 clean:=strings.TrimSpace(text)
 if tool==GoCompiler {
  if m:=goPackageResult.FindStringSubmatch(clean);m!=nil {
   if s.goPackages==nil {s.goPackages=make(map[string]int)}
   key:=map[string]string{"ok":"passed","FAIL":"failed","?":"skipped"}[m[1]]
   s.goPackages[key]++
  }
 }
 if tool==Vitest {
  if m:=vitestTotals.FindStringSubmatch(clean);m!=nil {
   counts:=make(map[string]int)
   for _,p:=range vitestCount.FindAllStringSubmatch(m[1],-1) { n,err:=strconv.Atoi(p[1]);if err==nil{counts[p[2]]=n} }
   if len(counts)>0{s.vitest=counts}
  }
 }
 if clean=="TAP version 13" || clean=="TAP version 14" { s.tapActive=true; s.tap=make(map[string]int) }
 if strings.HasPrefix(clean,"STEP ") { s.tapActive=false }
 if tool==NodeTest || s.tapActive {
  if m:=tapCount.FindStringSubmatch(clean);m!=nil {
   if s.tap==nil{s.tap=make(map[string]int)}
   n,err:=strconv.Atoi(m[2]);if err!=nil{return}
   key:=m[1];if key=="pass"{key="passed"};if key=="fail"{key="failed"}
   s.tap[key]=n
  }
 }
}

func (s *prismTestSummary) render(opts Options) string {
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 var out strings.Builder
 for _,entry:=range []struct{name string;counts map[string]int}{{"Go packages",s.goPackages},{"Vitest",s.vitest},{"Node Test",s.tap}} {
  if len(entry.counts)==0{continue}
  out.WriteString("\n"+terminal.Render(ui.StepLine(entry.name+" · reported totals"))+"\n")
  var nodes []ui.Node
  for _,status:=range []struct{key string;role ui.Role}{{"passed",ui.Success},{"failed",ui.Error},{"skipped",ui.Warning}} {
   if n,ok:=entry.counts[status.key];ok{role:=status.role;if n==0{role=ui.Muted};nodes=append(nodes,ui.ResultLine(role,strconv.Itoa(n)+" "+status.key))}
  }
  out.WriteString(terminal.Render(ui.Inline(" · ",nodes...))+"\n")
 }
 return out.String()
}
