package main

import (
 "os"
 "os/exec"
 "path/filepath"
 "strings"

 "github.com/rodkisten/rodlog/matching"
)

// Discover executable names without running them. Abort on an incomplete scan
// rather than infer confidence from a truncated inventory.
func scanPathExecutableNames(path string) []string {
 seen:=make(map[string]bool)
 var names []string
 count:=0
 for _,dir:=range filepath.SplitList(path) {
  if dir=="" {dir="."}
  f,err:=os.Open(dir)
  if err!=nil {continue}
  entries,err:=f.ReadDir(16385-count)
  f.Close()
  if err!=nil && len(entries)==0 {continue}
  count+=len(entries)
  if count>16384 {return nil}
  for _,entry:=range entries {
   name:=entry.Name()
   if seen[name] || !recoveryWord.MatchString(name) {continue}
   info,err:=os.Stat(filepath.Join(dir,name))
   if err!=nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111==0 {continue}
   seen[name]=true
   names=append(names,name)
  }
 }
 return names
}

func resolveRecoveryTool(tool string) string {
 if _,err:=exec.LookPath(tool);err==nil {return tool}
 if !recoveryWord.MatchString(tool) {return ""}
 names:=pathExecutableNames(os.Getenv("PATH"))
 candidate:=matching.Suggest(tool,names)
 if candidate=="" || strings.EqualFold(candidate,tool) {return ""}
 if _,err:=exec.LookPath(candidate);err!=nil {return ""}
 return candidate
}
