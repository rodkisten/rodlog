package main

import (
 "os/exec"
 "strings"
 "github.com/rodkisten/rodlog/matching"
)

// Only registered discovery providers may be queried.
func joinedToolRecovery(name string) []string {
 if len(name)>128 {return nil}
 var out, weak []string
 for _,tool:=range []string{"git","pnpm","docker","cargo","go"} {
  n:=len(tool)
  if len(name)<n+2 {continue}
  distance:=matching.DamerauLevenshtein(name[:n],tool)
  if distance>1 {
   // A two-edit tool prefix needs corroborating evidence from a known
   // subcommand, and must retain its initial letter.
   if distance!=2 || n<4 || name[0]!=tool[0] {continue}
   if _,err:=exec.LookPath(tool);err!=nil {continue}
   suffix:=name[n:]
   if candidate:=contextualJoinedSuffix(suffix,recoverySubcommands(tool));candidate!="" {
    weak=append(weak,tool+" "+candidate)
   }
   continue
  }
  if _,err:=exec.LookPath(tool);err!=nil {continue}
  suffix:=name[n:]
  if nested:=joinedNestedCandidate(tool,suffix);nested!="" {out=append(out,nested);continue}
  if tool=="git" {
   out=append(out,joinedGitRecovery(name)...)
   continue
  }
  choices:=mergeCommandChoices(discoverToolChoices(tool),documentedChoices(tool))
  var names []string
  for _,choice:=range choices {
   if len(choice.Argv)==2 && choice.Argv[0]==tool && recoveryWord.MatchString(choice.Argv[1]) {names=append(names,choice.Argv[1])}
  }
  if candidate:=joinedToolCandidate(suffix,names);candidate!="" {out=append(out,tool+" "+candidate)}
 }
 // Prefer the original, stricter path; do not guess among multiple
 // weakly supported tool prefixes.
 if len(out)==0 && len(weak)==1 {return weak}
 return out
}

func joinedToolCandidate(suffix string,names []string) string {
 for _,name:=range names {if name==suffix && !strings.Contains(name,"--") {return name}}
 return matching.Suggest(suffix,names)
}

// Known nested paths are a bounded seed catalog, not arbitrary help execution.
func joinedNestedCandidate(tool,suffix string) string {
 paths:=nestedRecoveryPaths()
 for _,path:=range paths[tool] {if strings.ReplaceAll(path," ","")==suffix {return tool+" "+path}}
 return ""
}

func nestedRecoveryPaths() map[string][]string {
 return map[string][]string{"git":{"remote rename","remote add","remote remove","remote show","worktree add","worktree list","stash pop","stash list"},"docker":{"compose up","compose down","compose ps","compose logs","compose build","container ls","image ls"}}
}
