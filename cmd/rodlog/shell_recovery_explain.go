package main

import (
 "encoding/json"
 "io"
 "os"
 "os/exec"
 "github.com/rodkisten/rodlog/matching"
)

func runRecoveryExplain(query string,stdout io.Writer) int {
 if !recoveryWord.MatchString(query) {return 2}
 names:=pathExecutableNames(os.Getenv("PATH"))
 rows:=matching.Explain(query,names)
 selected:=matching.Suggest(query,names)
 reason:="no_confident_match"
 if _,err:=exec.LookPath(query);err==nil {selected="";reason="existing_executable"} else if selected!="" {reason="selected"}
 if names==nil && reason!="existing_executable" {reason="empty_or_incomplete_inventory"}
 // Keep eligible candidates first so the output exposes ambiguity.
 top:=make([]matching.Explanation,0,20)
 for _,row:=range rows {if row.Reason=="eligible" || row.Reason=="exact_match" {if len(top)<20 {top=append(top,row)}}}
 for _,row:=range rows {if row.Reason!="eligible" && row.Reason!="exact_match" && len(top)<20 {top=append(top,row)}}
 if err:=json.NewEncoder(stdout).Encode(map[string]any{"query":query,"selected":selected,"reason":reason,"inventory_size":len(names),"candidates":top});err!=nil {return 1}
 return 0
}
