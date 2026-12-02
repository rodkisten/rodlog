package main

import (
 "strings"
 "github.com/rodkisten/rodlog/matching"
)

// Only authoritative native inventories may trigger pre-execution recovery.
func recoveryCheck(source string) int {
 if nestedBufferRecovery(source)!="" {return 0}
 if len(executableRecoveryChoices(source))>0 {return 0}
 tool,typo,_,_,ok:=recoveryBufferSpan(source)
 if !ok || resolveRecoveryTool(tool)!="git" {return 3}
 output,err:=discoverInventory(gitInventoryProvider{})
 if err!=nil || len(output)==0 {return 3}
 if !shouldRecover(typo,strings.Fields(string(output))) {return 3}
 return 0
}

func shouldRecover(typo string,names []string) bool {
 for _,name:=range names {if strings.EqualFold(name,typo) {return false}}
 var candidates []string
 for _,name:=range names {
  if recoveryWord.MatchString(name) && !strings.Contains(name,"--") {candidates=append(candidates,name)}
 }
 return matching.Suggest(typo,candidates)!=""
}
