package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismSourceIntegrity(t *testing.T){
 for _,tc:=range []struct{line,lang string}{
 {"10000 |     let n: u32 = \"界\";\n","rust"},
 {"    int(\"text\")\n","python"},
 {"      |     ^^^^^\n","rust"},
 }{
  if got:=ansi.Strip(prismSource(tc.line,tc.lang,Options{Color:true}));got!=tc.line{t.Fatalf("%q != %q",got,tc.line)}
 }
}
