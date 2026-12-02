package main

import (
 "os/exec"
 "strings"
 "github.com/rodkisten/rodlog/matching"
)

// Only registered discovery providers may be queried.
func joinedToolRecovery(name string) []string {
 if len(name)>128 {return nil}
 var out []string
 for _,tool:=range []string{"git","pnpm","docker","cargo","go"} {
  n:=len(tool)
  if len(name)<n+2 || matching.DamerauLevenshtein(name[:n],tool)>1 {continue}
  if _,err:=exec.LookPath(tool);err!=nil {continue}
  suffix:=name[n:]
  if tool=="git" {
   if candidate:=joinedGitRecovery(name);candidate!="" {out=append(out,candidate)}
   continue
  }
  choices:=mergeCommandChoices(discoverToolChoices(tool),documentedChoices(tool))
  var names []string
  for _,choice:=range choices {
   if len(choice.Argv)==2 && choice.Argv[0]==tool && recoveryWord.MatchString(choice.Argv[1]) {names=append(names,choice.Argv[1])}
  }
  if candidate:=joinedToolCandidate(suffix,names);candidate!="" {out=append(out,tool+" "+candidate)}
 }
 return out
}

func joinedToolCandidate(suffix string,names []string) string {
 for _,name:=range names {if name==suffix && !strings.Contains(name,"--") {return name}}
 return matching.Suggest(suffix,names)
}
