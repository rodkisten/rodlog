package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestClassifyGitAliases(t *testing.T) {
 choices:=[]CommandChoice{{Name:"checkout"},{Name:"co"}}
 classifyGitAliases(choices,"co\n")
 if choices[0].Kind!= "" || choices[1].Kind!=CandidateAlias {t.Fatalf("unexpected: %+v",choices)}
}

func TestPruneInventoryCache(t *testing.T) {
 dir:=t.TempDir()
 old:=filepath.Join(dir,strings.Repeat("a",64)+".json")
 fresh:=filepath.Join(dir,strings.Repeat("b",64)+".json")
 other:=filepath.Join(dir,"unrelated.json")
 for _,p:=range []string{old,fresh,other} {if err:=os.WriteFile(p,[]byte("{}"),0600);err!=nil {t.Fatal(err)}}
 now:=time.Now()
 for _,p:=range []string{old,other} {if err:=os.Chtimes(p,now.Add(-48*time.Hour),now.Add(-48*time.Hour));err!=nil {t.Fatal(err)}}
 pruneInventoryCache(dir,now)
 if _,err:=os.Stat(old);!os.IsNotExist(err) {t.Fatalf("old file retained: %v",err)}
 for _,p:=range []string{fresh,other} {if _,err:=os.Stat(p);err!=nil {t.Fatal(err)}}
}
