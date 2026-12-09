package rodlog

import (
 "testing"
 "strings"
 "github.com/charmbracelet/x/ansi"
)

func TestPackageDashboard(t *testing.T){
 input:="Progress: resolved 42, reused 30, downloaded 0, added 12, done\n"
 got,ok:=renderPrismPackages(input,PNPM,Options{Color:true})
 if !ok||ansi.Strip(got)!=" PNPM    "+input{t.Fatal(got)}
 if strings.Count(got,"\x1b[")<4{t.Fatal("expected independent semantic spans")}
}
