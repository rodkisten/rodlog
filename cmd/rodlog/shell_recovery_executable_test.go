package main

import (
 "os"
 "path/filepath"
 "testing"
)

func TestExecutableRecovery(t *testing.T) {
 dir:=t.TempDir()
 t.Setenv("PATH",dir)
 if err:=os.WriteFile(filepath.Join(dir,"git"),nil,0700);err!=nil {t.Fatal(err)}
 for _,source:=range []string{"gti","  gti  "} {
  got,ok:=executableRecovery(source)
  if !ok || got!=map[string]string{"gti":"git","  gti  ":"  git  "}[source] {t.Errorf("%q: %q %v",source,got,ok)}
 }
 for _,source:=range []string{"git","gti status","gti > out","gti &","gti;","'gti'","gti\n"} {
  if _,ok:=executableRecovery(source);ok {t.Errorf("unexpected recovery: %q",source)}
 }
}
