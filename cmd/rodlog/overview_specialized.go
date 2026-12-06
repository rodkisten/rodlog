package main

import (
 "regexp"
 "strconv"
 "strings"

 "github.com/rodkisten/rodlog"
)

var overviewTestCount=regexp.MustCompile(`^\s*(?:ℹ\s*)?(tests|pass|fail|skipped|cancelled|todo)\s+(\d+)\s*$`)
var overviewRustTests=regexp.MustCompile(`^test result: (?:ok|FAILED)\. (\d+) passed; (\d+) failed; (\d+) ignored;`)
var overviewVitestTests=regexp.MustCompile(`^\s*Tests\s+(?:(\d+) failed\s*\|\s*)?(\d+) passed\s*\((\d+)\)`)
var overviewDependencies=regexp.MustCompile(`(?:^|,\s*|\s+and\s+)(added|removed|changed)\s+(\d+)\s+packages?`)
var overviewAudit=regexp.MustCompile(`^\s*(\d+) vulnerabilities?\s*(?:\(([^)]*)\))?\s*$`)
var overviewAuditClean=regexp.MustCompile(`^\s*found 0 vulnerabilities\s*$`)
var overviewDockerCache=regexp.MustCompile(`^#(\d+)\s+(CACHED|DONE)(?:\s|$)`)
var overviewStack=regexp.MustCompile(`^\s+at\s+.+`)

type overviewSpecialized struct {
 tests map[string]int
 dependencies map[string]int
 audit map[string]any
 cache map[string]string
 frames []string
 durations []map[string]any
}

func overviewNumber(s string) int { n,_:=strconv.Atoi(s);return n }
func (a *overviewSpecialized) observe(e rodlog.Event) {
 line:=strings.TrimSpace(e.Text)
 if e.Tool==rodlog.NodeTest {
  if m:=overviewTestCount.FindStringSubmatch(line);m!=nil {
   if a.tests==nil {a.tests=map[string]int{}}
   a.tests[m[1]]=overviewNumber(m[2])
  }
 }
 if e.Tool==rodlog.Rust {
  if m:=overviewRustTests.FindStringSubmatch(line);m!=nil {
   if a.tests==nil {a.tests=map[string]int{}}
   a.tests["pass"]+=overviewNumber(m[1]);a.tests["fail"]+=overviewNumber(m[2]);a.tests["skipped"]+=overviewNumber(m[3])
  }
 }
 if e.Tool==rodlog.Vitest {
  if m:=overviewVitestTests.FindStringSubmatch(line);m!=nil {
   a.tests=map[string]int{"pass":overviewNumber(m[2]),"fail":overviewNumber(m[1]),"tests":overviewNumber(m[3])}
  }
 }
 if e.Tool==rodlog.NPM || e.Tool==rodlog.PNPM {
  for _,m:=range overviewDependencies.FindAllStringSubmatch(line,-1) {
   if a.dependencies==nil {a.dependencies=map[string]int{}}
   a.dependencies[m[1]]=overviewNumber(m[2])
  }
  if m:=overviewAudit.FindStringSubmatch(line);m!=nil {a.audit=map[string]any{"total":overviewNumber(m[1]),"breakdown":m[2]}}
  if overviewAuditClean.MatchString(line) {a.audit=map[string]any{"total":0}}
 }
 if e.Tool==rodlog.Docker {
  if m:=overviewDockerCache.FindStringSubmatch(line);m!=nil {
   if a.cache==nil {a.cache=map[string]string{}}
   if len(a.cache)<4096 || a.cache[m[1]]!="" {a.cache[m[1]]=m[2]}
  }
 }
 if overviewStack.MatchString(e.Text) && len(a.frames)<64 {
  if len(line)>4096 {line=line[:4096]}
  a.frames=append(a.frames,line)
 }
 if e.Semantic!=nil && e.Semantic.DurationMs>0 && len(a.durations)<128 {
  a.durations=append(a.durations,map[string]any{"label":e.Semantic.Label,"duration_ms":e.Semantic.DurationMs})
 }
}
func (a *overviewSpecialized) components() []map[string]any {
 var out []map[string]any
 if a.tests!=nil {out=append(out,map[string]any{"type":"test-results","counts":a.tests})}
 if a.dependencies!=nil {out=append(out,map[string]any{"type":"dependency-changes","counts":a.dependencies})}
 if a.audit!=nil {out=append(out,map[string]any{"type":"security-audit","summary":a.audit})}
 if a.cache!=nil {
  hits:=0
  for _,status:=range a.cache {if status=="CACHED" {hits++}}
  out=append(out,map[string]any{"type":"cache-stats","hits":hits,"completed_uncached":len(a.cache)-hits,"observed_steps":len(a.cache)})
 }
 if len(a.frames)>0 {out=append(out,map[string]any{"type":"stack-trace","frames":a.frames})}
 if len(a.durations)>0 {out=append(out,map[string]any{"type":"duration-chart","items":a.durations})}
 return out
}
