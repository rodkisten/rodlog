package rodlog

import (
 "strings"
 "testing"

 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestResponsiveProcessBadge(t *testing.T) {
 compact := prismProcessBadge(Options{Color:true,ViewportWidth:24},ui.Go,"ERROR",ui.Error)
 regular := prismProcessBadge(Options{Color:true,ViewportWidth:44},ui.Go,"ERROR",ui.Error)
 if ansi.StringWidth(compact)!=12 || ansi.StringWidth(regular)!=17 {
  t.Fatalf("unexpected badge widths: %d / %d",ansi.StringWidth(compact),ansi.StringWidth(regular))
 }
 if !prismPill.MatchString(compact) { t.Fatal("compact badge is not recognized") }
}

func TestResponsiveTreeContinuation(t *testing.T) {
 input := "├─ "+wrapANSI("36","Downloading several packages with Unicode 日本語")
 for _,width:=range []int{24,32,44} {
  got:=wrapPrismSurface(input,width)
  lines:=strings.Split(got,"\n")
  for i,line:=range lines {
   if ansi.StringWidth(line)>width { t.Fatalf("width %d: %q",width,line) }
   if i>0 && !strings.HasPrefix(ansi.Strip(line),"│  ") { t.Fatalf("missing continuation gutter: %q",line) }
  }
  if !strings.Contains(got,"\x1b[36m") { t.Fatal("lost ANSI style") }
 }
}
