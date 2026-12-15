package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestVitestHierarchicalLayout(t *testing.T) {
 input:=" × tests/session.test.ts (6 tests | 2 failed | 1 skipped) 96ms\r\n"
 got,ok:=renderPrismVitestResult(input,Options{Color:true,ViewportWidth:58})
 if !ok {t.Fatal("not recognized")}
 plain:=ansi.Strip(got)
 if !strings.Contains(plain,"tests/session.test.ts\r\n  (6 tests | 2 failed | 1 skipped) 96ms") {t.Fatal(plain)}
 wide,_:=renderPrismVitestResult(input,Options{Color:true,ViewportWidth:120})
 if strings.Count(wide,"\n")!=1 {t.Fatal(wide)}
}
