package main

import (
 "encoding/json"
 "fmt"
 "io"
 "time"
)

type recoveryCase struct { Group, Source string; Want int }
type recoveryResult struct {
 Group string `json:"group"`
 Source string `json:"source"`
 Want int `json:"want"`
 Got int `json:"got"`
 MS float64 `json:"ms"`
}
func recoveryCases() []recoveryCase {
 var cases []recoveryCase
 add:=func(group string,want int,inputs ...string){for _,s:=range inputs {cases=append(cases,recoveryCase{group,s,want})}}
 add("executables",0,"gti","got","pnmp","pnmo","pnpo","pmpm","eecho")
 add("git",0,"git stauts","git chekout","git comit","git stsh","git brnch")
 add("joined",0,"gitcommit","gitcomkt","gotcommit","gitstatus","gitstsh","pnpminstall","pnpminstal","pnmpinstall","pnlminstall","dockerps","dockerrun","cargobuid","cargotest","gotest")
 add("nested",0,"dockercomposeup","dockercomposedown","dockercomposelogs","gitremoterename","gitremoteadd","gitworktreeadd","gitstashpop")
 add("arguments",0,`gitcommit -m "minha mensagem"`,"gitstatus --short","pnpminstall --frozen-lockfile","dockercomposeup -d","gitremoterename origin upstream")
 add("valid",3,"git","git status","git commit","pnpm","pnpm install","docker ps","cargo build","go test",`echo "ok"`,"ls -la")
 add("safety",3,"0","1","onominatall","zzzzzzzzzzzzzz","gti > output.txt","gti &","gti; echo ok","gti | cat","FOO=bar gti","'gti'","")
 add("future",3,"git st atus","dockercomposup","git status --verbsoe")
 // The first typo is already recoverable; this does not verify the second.
 add("partial",0,"git remtoe renmae")
 return cases
}
func runKitchenSink(args []string,stdout,stderr io.Writer) int {
 asJSON,failedOnly:=false,false
 for _,arg:=range args {switch arg {case "--json":asJSON=true;case "--failed":failedOnly=true;default:fmt.Fprintln(stderr,"usage: rodlog shell kitchen-sink [--json] [--failed]");return 2}}
 rows:=make([]recoveryResult,0)
 cases:=recoveryCases()
 failures:=0
 var total float64
 for _,c:=range cases {
  start:=time.Now()
  got:=recoveryCheck(c.Source)
  ms:=float64(time.Since(start))/float64(time.Millisecond)
  total+=ms
  if got!=c.Want {failures++}
  if !failedOnly || got!=c.Want {rows=append(rows,recoveryResult{c.Group,c.Source,c.Want,got,ms})}
 }
 if asJSON {
  if err:=json.NewEncoder(stdout).Encode(map[string]any{"total":len(cases),"passed":len(cases)-failures,"failed":failures,"total_ms":total,"mean_ms":total/float64(len(cases)),"results":rows});err!=nil{return 1}
 } else {
  for _,r:=range rows {mark:="✓";if r.Got!=r.Want {mark="✗"};fmt.Fprintf(stdout,"%s %-12s %-40q %8.2f ms [%d/%d]\n",mark,r.Group,r.Source,r.MS,r.Got,r.Want)}
  fmt.Fprintf(stdout,"Rodlog · Kitchen Sink: %d/%d passed · %.2f ms total · %.2f ms mean\n",len(cases)-failures,len(cases),total,total/float64(len(cases)))
 }
 if failures>0{return 1};return 0
}
