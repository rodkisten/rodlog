package main

import (
 "strings"
 "github.com/rodkisten/rodlog/matching"
)

// The diagnostic check and interactive recovery use the same candidate plan.
func recoveryCheck(source string) int {
 if len(recoveryBufferChoices(source))>0 {return 0}
 return 3
}

func shouldRecover(typo string,names []string) bool {
 return recoverySubcommandCandidate(typo,names)!=""
}

func recoverySubcommandCandidate(typo string,names []string) string {
 for _,name:=range names {if strings.EqualFold(name,typo) {return ""}}
 return matching.Suggest(typo,safeRecoveryNames(names))
}

func safeRecoveryNames(names []string) []string {
 var candidates []string
 for _,name:=range names {
  if recoveryWord.MatchString(name) && !strings.Contains(name,"--") {candidates=append(candidates,name)}
 }
 return candidates
}
