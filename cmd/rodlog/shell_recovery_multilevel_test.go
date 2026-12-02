package main

import (
 "os/exec"
 "testing"
)

func TestResolveRecoveryTool(t *testing.T) {
 if _,err:=exec.LookPath("git");err!=nil {t.Skip("git unavailable")}
 for _,name:=range []string{"got","gti","igt"} {
  if _,err:=exec.LookPath(name);err==nil {continue}
  if got:=resolveRecoveryTool(name);got!="git" {t.Fatalf("%s: %s",name,got)}
 }
 if resolveRecoveryTool("rodlog-nonexistent-xyz")!="" {t.Fatal("unexpected correction")}
}
