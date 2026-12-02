package main

import (
 "os"
 "path/filepath"
 "testing"
)

func TestResolveRecoveryTool(t *testing.T) {
 dir:=t.TempDir()
 t.Setenv("PATH",dir)
 for _,name:=range []string{"git","pnpm"} {
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte("fixture"),0700);err!=nil {t.Fatal(err)}
 }
 for _,tc:=range []struct{input,want string}{{"got","git"},{"gti","git"},{"igt","git"},{"pnmp","pnpm"},{"git","git"},{"rodlog-nonexistent-xyz",""}} {
  if got:=resolveRecoveryTool(tc.input);got!=tc.want {t.Errorf("%s: got %q want %q",tc.input,got,tc.want)}
 }
 if err:=os.WriteFile(filepath.Join(dir,"got"),[]byte("fixture"),0700);err!=nil {t.Fatal(err)}
 if got:=resolveRecoveryTool("got");got!="got" {t.Fatal("existing executable replaced")}
 if err:=os.WriteFile(filepath.Join(dir,"plain"),nil,0600);err!=nil {t.Fatal(err)}
 for _,name:=range pathExecutableNames(dir) {if name=="plain" {t.Fatal("nonexecutable included")}}
}
