package main

import (
 "os/exec"
 "strings"

 "github.com/rodkisten/rodlog/matching"
)

// Only registered tools and fixed discovery invocations are considered.
func recoverySubcommands(tool string) []string {
 if _,err:=exec.LookPath(tool);err!=nil {return nil}
 if tool=="git" {
  output,err:=discoverInventory(gitInventoryProvider{})
  if err!=nil {return nil}
  return strings.Fields(string(output))
 }
 choices:=mergeCommandChoices(discoverToolChoices(tool),documentedChoices(tool))
 var names []string
 for _,choice:=range choices {
  if len(choice.Argv)==2 && choice.Argv[0]==tool {names=append(names,choice.Argv[1])}
 }
 return safeRecoveryNames(names)
}

// A known subcommand supplies context for a one-edit executable correction.
// An ambiguous command path is not recoverable, even if both words look close.
func contextualToolCorrection(tool,subcommand string,inventory func(string) []string) string {
 if len(tool)<2 || !recoveryWord.MatchString(tool) || !recoveryWord.MatchString(subcommand) {return ""}
 var best string
 for _,known:=range []string{"git","pnpm","docker","cargo","go"} {
  if matching.DamerauLevenshtein(tool,known)!=1 {continue}
  candidate:=joinedToolCandidate(subcommand,safeRecoveryNames(inventory(known)))
  if candidate=="" {continue}
  path:=known+" "+candidate
  if best!="" && best!=path {return ""}
  best=path
 }
 return best
}

// Two-edit suffix recovery is deliberately restricted to longer words with
// a stable prefix and a unique nearest candidate. It does not relax Suggest.
func contextualJoinedSuffix(suffix string,names []string) string {
 if len(suffix)<6 {return ""}
 best:=""
 distance:=3
 ambiguous:=false
 for _,name:=range safeRecoveryNames(names) {
  if !strings.HasPrefix(name,suffix[:2]) {continue}
  d:=matching.DamerauLevenshtein(suffix,name)
  if d>2 || d>distance {continue}
  if d<distance {best,distance,ambiguous=name,d,false;continue}
  if name!=best {ambiguous=true}
 }
 if ambiguous {return ""}
 return best
}
