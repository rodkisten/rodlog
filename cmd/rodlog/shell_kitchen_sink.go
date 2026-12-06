package main

import (
 "encoding/json"
 "fmt"
 "io"
 "time"
 "slices"
 "sort"
 "math"
)

type recoveryCase struct { Group, Source string; Want int }
type recoveryResult struct {
 Group string `json:"group"`
 Source string `json:"source"`
 Want int `json:"want"`
 Got int `json:"got"`
 MS float64 `json:"ms"`
 Expected string `json:"expected,omitempty"`
 Choices []string `json:"choices,omitempty"`
 Passed bool `json:"passed"`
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
 add("multi-typo",0,"git remtoe renmae","got comit","gti stauts","got status","gutcommit","pnpninstal","pmominsatl",`got comit -m "mensagem"`)
 add("safety",3,"got xyzzy","got comit | cat","got comit > out","'got' comit")
 return cases
}
func runKitchenSink(args []string,stdout,stderr io.Writer) int {
 before:=recoveryMetricSnapshot()
 asJSON,failedOnly,plain,tui,overview:=false,false,false,false,false
 for _,arg:=range args {switch arg {case "--overview":overview=true;case "--json":asJSON=true;case "--failed":failedOnly=true;case "--plain":plain=true;case "--tui":tui=true;default:fmt.Fprintln(stderr,"usage: rodlog shell kitchen-sink [--json] [--failed] [--plain] [--tui] [--overview]");return 2}}
 rows:=make([]recoveryResult,0)
 cases:=recoveryCases()
 failures:=0
 var total float64
 var durations []float64
 for _,c:=range cases {
  start:=time.Now()
  choices:=recoveryBufferChoices(c.Source)
  got:=3
  if len(choices)>0 {got=0}
  expected:=recoveryExpected(c.Source)
  passed:=got==c.Want && (expected=="" || slices.Contains(choices,expected))
  ms:=float64(time.Since(start))/float64(time.Millisecond)
  total+=ms
  durations=append(durations,ms)
  if !passed {failures++}
  if !failedOnly || !passed {rows=append(rows,recoveryResult{c.Group,c.Source,c.Want,got,ms,expected,choices,passed})}
 }
 sort.Float64s(durations)
 p50,p95,p99:=recoveryPercentile(durations,0.50),recoveryPercentile(durations,0.95),recoveryPercentile(durations,0.99)
 metrics:=recoveryMetricSnapshot()
 for key,value:=range before {metrics[key]-=value}
 if overview {
  if err:=writeRecoveryOverview(stdout,len(cases),failures,total,p50,p95,p99,metrics,rows);err!=nil{return 1}
 } else if asJSON {
  if err:=json.NewEncoder(stdout).Encode(map[string]any{"total":len(cases),"passed":len(cases)-failures,"failed":failures,"total_ms":total,"mean_ms":total/float64(len(cases)),"p50_ms":p50,"p95_ms":p95,"p99_ms":p99,"metrics":metrics,"results":rows});err!=nil{return 1}
 } else {
  if tui && !plain {if renderKitchenRodtui(stdout,stderr,len(cases),failures,total,p50,p95,p99,metrics,rows)==nil {if failures>0{return 1};return 0};fmt.Fprintln(stderr,"Rodtui unavailable; using terminal dashboard")}
  for _,r:=range rows {mark:="✓";if !r.Passed {mark="✗"};fmt.Fprintf(stdout,"%s %-12s %-40q %8.2f ms [%d/%d]\n",mark,r.Group,r.Source,r.MS,r.Got,r.Want);if !r.Passed && r.Expected!="" {fmt.Fprintf(stdout,"  expected: %q; choices: %q\n",r.Expected,r.Choices)}}
  if !plain {renderKitchenDashboard(stdout,len(cases),failures,total,p50,p95,p99,metrics);if failures>0{return 1};return 0}
  fmt.Fprintf(stdout,"Rodlog · Kitchen Sink: %d/%d passed · %.2f ms total · %.2f ms mean\n",len(cases)-failures,len(cases),total,total/float64(len(cases)))
  fmt.Fprintf(stdout,"Latency · p50 %.2f ms · p95 %.2f ms · p99 %.2f ms\n",p50,p95,p99)
  for _,name:=range []string{"path","provider"} {fmt.Fprintf(stdout,"Cache %s · L1 %d · L2 %d · miss %d · %.2f ms\n",name,metrics[name+"_memory_hits"],metrics[name+"_disk_hits"],metrics[name+"_misses"],float64(metrics[name+"_ns"])/1e6)}
 }
 if failures>0{return 1};return 0
}

func recoveryExpected(source string) string {
 return map[string]string{
 "gti":"git","got":"git","pnmp":"pnpm","pnmo":"pnpm","pnpo":"pnpm","pmpm":"pnpm","eecho":"echo",
 "git stauts":"git status","git chekout":"git checkout","git comit":"git commit","git stsh":"git stash","git brnch":"git branch",
 "gitcommit":"git commit","gitcomkt":"git commit","gotcommit":"git commit","gitstatus":"git status","gitstsh":"git stash",
 "pnpminstall":"pnpm install","pnpminstal":"pnpm install","pnmpinstall":"pnpm install","pnlminstall":"pnpm install",
 "dockerps":"docker ps","dockerrun":"docker run","cargobuid":"cargo build","cargotest":"cargo test","gotest":"go test",
 "dockercomposeup":"docker compose up","dockercomposedown":"docker compose down","dockercomposelogs":"docker compose logs",
 "gitremoterename":"git remote rename","gitremoteadd":"git remote add","gitworktreeadd":"git worktree add","gitstashpop":"git stash pop",
 `gitcommit -m "minha mensagem"`:`git commit -m "minha mensagem"`,
 "gitstatus --short":"git status --short","pnpminstall --frozen-lockfile":"pnpm install --frozen-lockfile",
 "dockercomposeup -d":"docker compose up -d","gitremoterename origin upstream":"git remote rename origin upstream",
 "git remtoe renmae":"git remote rename",
 "got comit":"git commit","gti stauts":"git status","got status":"git status",
 "gutcommit":"git commit","pnpninstal":"pnpm install","pmominsatl":"pnpm install",
 `got comit -m "mensagem"`:`git commit -m "mensagem"`,
 }[source]
}

 // recoveryPercentile uses nearest rank on sorted samples.
func recoveryPercentile(sorted []float64,p float64) float64 {
 if len(sorted)==0 {return 0}
 i:=int(math.Ceil(p*float64(len(sorted))))-1
 if i<0 {i=0};if i>=len(sorted){i=len(sorted)-1}
 return sorted[i]
}
